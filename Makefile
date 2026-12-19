default:
	go build -o sieve-extprogram-mqtt ./cmd/sieve-extprogram-mqtt

demo:
	go build -o sieve-extprogram-mqtt-demo ./cmd/demo

clean:
	rm sieve-extprogram-mqtt