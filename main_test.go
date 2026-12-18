package main

import (
	"archive/zip"
	"bytes"
	"image/color"
	"testing"
)

func TestConvertMap(t *testing.T) {
	var in bytes.Buffer
	zw := zip.NewWriter(&in)
	osu := "[Events]\n0,0,\"bg.jpg\",0,0\n[HitObjects]\n256,192,1000,1,0\n"
	w, _ := zw.Create("Artist - Title (Mapper) [Insane].osu")
	w.Write([]byte(osu))
	w, _ = zw.Create("bg.jpg")
	w.Write([]byte("oldimage"))
	w, _ = zw.Create("audio.mp3")
	w.Write([]byte("audio"))
	zw.Close()
	out, err := convert(in.Bytes(), color.RGBA{255, 255, 255, 255}, 100, true, 35)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][]byte{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b := make([]byte, 0)
		buf := new(bytes.Buffer)
		buf.ReadFrom(rc)
		rc.Close()
		got[f.Name] = buf.Bytes()
		_ = b
	}
	if string(got["Artist - Title (Mapper) [Insane].osu"]) != osu {
		t.Fatal(".osu changed! checksum would break")
	}
	if string(got["bg.jpg"]) == "oldimage" {
		t.Fatal("bg not replaced")
	}
	if string(got["audio.mp3"]) != "audio" {
		t.Fatal("audio changed")
	}
}
