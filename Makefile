dev:
	go tool templ generate --watch --proxy="http://localhost:8080" --cmd="go run ."

start: 
	go run .
generate-templ:
	go tool templ generate
