# Stock Gallery

## About

Display a 5-year chart for a specified stock code to identify the best times to buy or sell.

This tool simply arranges and displays charts from Yahoo! Finance. It’s simple but surprisingly useful for me.

## Usage

```shell
go run cmd/fetch/main.go 9064.T,7203.T,6752.T,9501.T,8136.T,9064.T,2220.T,5253.T,5032.T,4661.T,9432.T,3778.T,3382.T > chart.json
cat chart.json | go run cmd/chart/main.go > docs/index.html
```

To get the same charts as one PNG image, for places that cannot run
JavaScript such as Slack:

```shell
go run ./cmd/png < chart.json > chart.png
```

The charts are in four columns; `-columns` sets another number.
Each chart keeps its size, so fewer columns help where the image is
shrunk to a fixed width, as Slack does.

To get stocks that rose, or stocks that fell, as one image with a row for
each stock (its name, the lines of its prices and its change):

```shell
go run ./cmd/sparkline < stocks.json > up.png
```

The input is described in `cmd/sparkline/main.go`. The names may be Japanese;
`-font` sets the font file, which defaults to Noto Sans CJK on Debian and Ubuntu.

## Demo

<https://oooooooo.github.io/stock-gallery/>

## License

MIT
