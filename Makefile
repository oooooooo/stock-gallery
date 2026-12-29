default:
	go build -o fetch cmd/fetch/main.go
	go build -o chart cmd/chart/main.go
	go build -o png ./cmd/png
	go build -o sparkline ./cmd/sparkline

clean:
	rm -f fetch
	rm -f chart
	rm -f png
	rm -f sparkline
