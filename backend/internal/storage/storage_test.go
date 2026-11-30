package storage

import (
	"errors"
	"testing"
)

func TestValidateUploadAcceptsSupportedImages(t *testing.T) {
	extension, visibility, err := ValidateUpload(KindLogo, "image/png; charset=binary", 1024)
	if err != nil {
		t.Fatalf("logo upload rejected: %v", err)
	}
	if extension != ".png" || visibility != VisibilityPublic {
		t.Fatalf("got extension %q visibility %q", extension, visibility)
	}
	if _, _, err := ValidateUpload(KindFavicon, "image/x-icon", 512); err != nil {
		t.Fatalf("ico favicon rejected: %v", err)
	}
	if _, visibility, err := ValidateUpload(KindManifest, "application/pdf", 2048); err != nil {
		t.Fatalf("manifest rejected: %v", err)
	} else if visibility != VisibilityPrivate {
		t.Fatalf("manifest visibility = %q, want private", visibility)
	}
}

func TestValidateUploadRejectsUnsupportedInput(t *testing.T) {
	cases := []struct {
		name        string
		kind        Kind
		contentType string
		size        int64
		want        error
	}{
		{"unknown kind", Kind("screenshot"), "image/png", 10, ErrInvalidKind},
		{"svg logo", KindLogo, "image/svg+xml", 10, ErrInvalidType},
		{"executable document", KindInvoice, "application/x-msdownload", 10, ErrInvalidType},
		{"empty file", KindBanner, "image/png", 0, ErrEmptyFile},
		{"oversized logo", KindLogo, "image/png", (5 << 20) + 1, ErrFileTooLarge},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := ValidateUpload(test.kind, test.contentType, test.size)
			if !errors.Is(err, test.want) {
				t.Fatalf("got error %v, want %v", err, test.want)
			}
		})
	}
}

func TestSafeFilenameStripsPathsAndHeaderSyntax(t *testing.T) {
	got := SafeFilename("..\\..\\evil\"name\r\n.png", ".png")
	if got != "evil-name--.png" {
		t.Fatalf("got %q", got)
	}
	if got := SafeFilename("   ", ".pdf"); got != "file.pdf" {
		t.Fatalf("empty fallback got %q", got)
	}
}
