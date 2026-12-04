# quote-box

A tiny CLI that prints a famous quote and its author. All 1,655 quotes are embedded in the binary, so it works offline.

## Install

```sh
go install github.com/TechieQuokka/quote-box/cmd/quote@latest
```

Requires Go 1.27 or later.

## Usage

```sh
quote        # random quote
quote 100    # quote #100
quote 2000   # numbers past the total wrap around (2000 → #345)
```

```
"A house divided against itself cannot stand."
  — Abraham Lincoln (#1)
```

The number must be a positive integer. Zero, negative numbers, non-integers, values beyond int64, and extra arguments print an error and exit with status 1.

## Data

Quotes come from [dwyl/quotes](https://github.com/dwyl/quotes), licensed under GPL-2.0.

## License

[GPL-2.0](LICENSE)
