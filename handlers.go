package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	neturl "net/url"
	"strconv"
	"strings"

	"github.com/dottmp/asduptime/components"
	"github.com/dottmp/asduptime/db"
)

// ─── handlePage ────────────────────────────────────
func (s *Server) handlePage(w http.ResponseWriter, r *http.Request, footer components.FooterLinks) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	monitors, err := s.store.ListMonitorsWithStatus()
	if err != nil {
		log.Printf("list monitors: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.Layout(footer, components.MonitorPage(monitors)).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

func (s *Server) handleMonitorRow(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	ms, err := s.store.GetMonitorStatus(id)
	if errors.Is(err, sql.ErrNoRows) {
		// the monitor was deleted while a page still had it on screen
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get monitor status %v %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.MonitorRow(ms).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

// ─── monitors ──────────────────────────────────────

func (s *Server) renderFormError(w http.ResponseWriter, r *http.Request, fieldID string, msg string) {
	w.WriteHeader(http.StatusUnprocessableEntity)

	if err := components.FieldError(fieldID, msg).Render(r.Context(), w); err != nil {
		log.Printf("render form error: %v", err)
	}
}

type monitorForm struct {
	Name            string
	URL             string
	IntervalSeconds int
	TimeoutSeconds  int
	Retries         int
}

// parseMonitorForm reads and validates the fields shared by add and edit.

func parseMonitorForm(r *http.Request) (monitorForm, string) {
	name := strings.TrimSpace(r.FormValue("name"))
	url := strings.TrimSpace(r.FormValue("url"))

	if name == "" {
		return monitorForm{}, "name is required"
	}

	if url == "" {
		return monitorForm{}, "url is required"
	}

	parsed, err := neturl.Parse(url)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		log.Printf("validate form invalid url %q", url)
		return monitorForm{}, "url must start with http:// or https://"
	}

	interval, err := strconv.Atoi(r.FormValue("interval_seconds"))
	if err != nil || !db.ValidInterval(interval) {
		return monitorForm{}, "pick a check interval"
	}

	timeout, err := strconv.Atoi(r.FormValue("timeout_seconds"))
	if err != nil || !db.ValidTimeout(timeout) {
		return monitorForm{}, "pick a request timeout"
	}

	retries, err := strconv.Atoi(r.FormValue("retries"))
	if err != nil || !db.ValidRetries(retries) {
		return monitorForm{}, "pick a retry count"
	}

	return monitorForm{
		Name:            name,
		URL:             url,
		IntervalSeconds: interval,
		TimeoutSeconds:  timeout,
		Retries:         retries,
	}, ""
}

func (s *Server) handleAddMonitor(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		log.Printf("parse form %v", err)
		http.Error(w, "error parsing form", http.StatusBadRequest)
		return
	}

	form, errMsg := parseMonitorForm(r)
	if errMsg != "" {
		s.renderFormError(w, r, "add-error", errMsg)
		return
	}

	id, err := s.store.AddMonitor(form.Name, form.URL, form.IntervalSeconds, form.TimeoutSeconds, form.Retries)
	if err != nil {
		log.Printf("add monitor %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	m := db.Monitor{
		ID:              id,
		Name:            form.Name,
		URL:             form.URL,
		IntervalSeconds: form.IntervalSeconds,
		TimeoutSeconds:  form.TimeoutSeconds,
		Retries:         form.Retries,
	}

	s.startCheck(m)

	ms := db.MonitorStatus{
		Monitor:   m,
		Status:    "unknown",
		Uptime24h: -1,
	}

	// Append the row first, then clear any previous error.
	if err := components.MonitorRow(ms).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
	if err := components.FieldError("add-error", "").Render(r.Context(), w); err != nil {
		log.Printf("render form error: %v", err)
	}
}

// Clone copies a monitor's settings into a new monitor without its history.
func (s *Server) handleCloneMonitor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	m, err := s.store.GetMonitor(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get monitor %d %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	name := m.Name + " clone"

	newID, err := s.store.AddMonitor(name, m.URL, m.IntervalSeconds, m.TimeoutSeconds, m.Retries)
	if err != nil {
		log.Printf("clone monitor %d %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	cloned := db.Monitor{
		ID:              newID,
		Name:            name,
		URL:             m.URL,
		IntervalSeconds: m.IntervalSeconds,
		TimeoutSeconds:  m.TimeoutSeconds,
		Retries:         m.Retries,
	}

	s.startCheck(cloned)

	ms := db.MonitorStatus{
		Monitor:   cloned,
		Status:    "unknown",
		Uptime24h: -1,
	}

	if err := components.MonitorRow(ms).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

// Edit form
func (s *Server) handleEditMonitorForm(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	m, err := s.store.GetMonitor(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get monitor %d %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.EditDialog(m).Render(r.Context(), w); err != nil {
		log.Printf("render edit dialog: %v", err)
	}
}

// Update
func (s *Server) handleUpdateMonitor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		log.Printf("parse form %v", err)
		http.Error(w, "error parsing form", http.StatusBadRequest)
		return
	}

	form, errMsg := parseMonitorForm(r)
	if errMsg != "" {
		s.renderFormError(w, r, "edit-error", errMsg)
		return
	}

	if err := s.store.UpdateMonitor(id, form.Name, form.URL, form.IntervalSeconds, form.TimeoutSeconds, form.Retries); err != nil {
		log.Printf("update monitor %d %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	ms, err := s.store.GetMonitorStatus(id)
	if err != nil {
		log.Printf("get monitor status %d %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.MonitorRow(ms).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

// Delete dialog
func (s *Server) handleDeleteDialog(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}

	m, err := s.store.GetMonitor(id)
	if errors.Is(err, sql.ErrNoRows) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if err != nil {
		log.Printf("get monitor %d %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.DeleteDialog(m).Render(r.Context(), w); err != nil {
		log.Printf("render delete dialog: %v", err)
	}
}

// Delete
func (s *Server) handleDeleteMonitor(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		log.Printf("bad id %v", err)
		http.Error(w, "bad id", http.StatusBadRequest)
		return

	}

	if err := s.store.DeleteMonitor(id); err != nil {
		log.Printf("delete monitor %v %v", id, err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
}

func (s *Server) handleMonitorsFragment(w http.ResponseWriter, r *http.Request) {
	statuses, err := s.store.ListMonitorsWithStatus()
	if err != nil {
		log.Printf("list monitors with statuses %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if err := components.Monitors(statuses).Render(r.Context(), w); err != nil {
		log.Printf("render page: %v", err)
	}
}
