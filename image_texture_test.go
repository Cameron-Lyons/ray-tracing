package main

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

var _ texture = image_texture{}

func TestImageTextureMissingFile(t *testing.T) {
	tex := new_image_texture(filepath.Join(t.TempDir(), "missing.png"))
	got := tex.value(0.5, 0.5, Vec3{})
	want := Vec3{0, 1, 1}
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestImageTextureSamplesPNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	img.SetRGBA(1, 0, color.RGBA{G: 255, A: 255})
	img.SetRGBA(0, 1, color.RGBA{B: 255, A: 255})
	img.SetRGBA(1, 1, color.RGBA{R: 255, G: 255, B: 255, A: 255})

	path := filepath.Join(t.TempDir(), "test.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		_ = f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	tex := new_image_texture(path)
	cases := []struct {
		u, v float64
		want Vec3
	}{
		{0, 1, Vec3{1, 0, 0}},
		{1, 1, Vec3{0, 1, 0}},
		{0, 0, Vec3{0, 0, 1}},
		{1, 0, Vec3{1, 1, 1}},
	}
	for _, tc := range cases {
		if got := tex.value(tc.u, tc.v, Vec3{}); got != tc.want {
			t.Errorf("value(%v, %v) = %v, want %v", tc.u, tc.v, got, tc.want)
		}
	}
}
