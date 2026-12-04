# fonts.fireflyzero.com

The source code for [fonts.fireflyzero.com](https://fonts.fireflyzero.com/), a web catalog of fonts that can be used in [Firefly Zero](https://fireflyzero.com/) with the `draw_text` function.

## Building locally

1. [Install task](https://taskfile.dev/)
1. `task build`
1. `task serve`

## Adding new fonts

All fonts are stored in [bdf](./bdf/) directory in [BDF](https://en.wikipedia.org/wiki/Glyph_Bitmap_Distribution_Format) format. We do not modify any of the font files in any way. If there are bugs in font files, please report them upstream to the original authors and then we can sync the fonts back when the changes are applied.

When a new font family is added, it needs to be added in [families.go](./generator/families.go).

## License

The font website generator is licensed under GPL-3.0. The fonts are provided under various licenses which you can find on the website (along with the author name). You don't need to worry about it, though: we only include fonts that you can freely use in any apps or games, including closed-source and commercial ones. Crediting the original author often is not legally required but it's always a respectful thing to do.
