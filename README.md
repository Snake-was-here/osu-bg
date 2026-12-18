# OSU//BG

[![Download OSU-BG.exe](assets/download.png)](https://github.com/Snake-was-here/osu-bg/releases/download/v0.4.1/OSU-BG.exe)


Replace osu! beatmap backgrounds with a solid colour or your own image,
rrtyui-style. White, charcoal, grey, custom hex, or custom picture.
Batch up to 727 maps at once.

![preview](assets/preview.gif)

Single lightweight Windows .exe (~5.8 MB), no install, runs 100% locally.

## Download

### [⬇ Download OSU-BG.exe](https://github.com/Snake-was-here/osu-bg/releases/download/v0.4.1/OSU-BG.exe)

Direct download, no GitHub account needed. Windows may show a SmartScreen
warning because the exe is unsigned: More info -> Run anyway.

![status](https://img.shields.io/badge/osu!-stable-c6ff00)

## Why

Most players use 100% background dim. Some of us read better on white or
charcoal: jumps look smaller, circles pop less, eyes relax. This tool
swaps the background image inside a downloaded .osz so every map can
have the background you actually want.

## Use

1. Download `OSU-BG.exe` from Releases and run it.
   Windows SmartScreen may warn because the exe is unsigned:
   More info -> Run anyway.
2. Your browser opens the local UI (127.0.0.1). Nothing uploads anywhere.
3. Drop up to 20 `.osz` maps, pick White / Charcoal / Grey / custom hex /
   custom image, click GENERATE.
4. Double-click the generated `-bg.osz` files to import into osu! stable.
5. Set background dim to **0%** to see the new background.
6. If a map was already imported, delete the old mapset in-game first,
   otherwise osu! may keep the old background.

## Scores / pp

Only background image files are replaced. Difficulty (.osu) files stay
byte-identical, so the beatmap checksum is unchanged and scores submit
to the ranked map normally. Storyboards and videos can still cover the
background.

## Privacy

Runs fully offline on your computer. No data collection, no analytics,
no accounts, no network requests. Your files never leave your machine.

## Disclaimer

Fan-made tool, not affiliated with osu! or ppy Pty Ltd. Provided as-is,
without warranty; use at your own risk and keep backups of original maps.
In theory this violates nothing: it only swaps the background image, like
background dim or a skin, and gameplay files are untouched. This is not
legal advice; osu! staff have the final say on their rules.

## Build from source

Go, standard library only:

```
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o OSU-BG.exe .
```

## License

MIT
