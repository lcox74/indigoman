
build:
    @mkdir -p ./bin
    @go build -o ./bin/indigoman .

run:
    @go run . index

search query:
    @go run . search {{ query }}

clean:
    @rm -r ./bin
