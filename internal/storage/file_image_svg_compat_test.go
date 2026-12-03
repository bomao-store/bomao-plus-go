package storage

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestSaveImageUploadAcceptsRealWorldSVG(t *testing.T) {
	cases := map[string]string{
		"icon":          `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 3l18 18"/><circle cx="12" cy="12" r="10"/></svg>`,
		"xml-decl":      `<?xml version="1.0" encoding="UTF-8"?><svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><rect width="20" height="20" fill="#fff"/></svg>`,
		"xlink":         `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="20" height="20"><defs><symbol id="a"><path d="M0 0h10v10z"/></symbol></defs><use xlink:href="#a"/></svg>`,
		"gradient":      `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><defs><linearGradient id="g" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fff"/><stop offset="1" stop-color="#000"/></linearGradient></defs><rect width="20" height="20" fill="url(#g)"/></svg>`,
		"comment":       `<!-- exported --><svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0L1 1"/></svg>`,
		"bom":           "\ufeff" + `<svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`,
		"doctype":       `<?xml version="1.0" encoding="UTF-8"?><!DOCTYPE svg PUBLIC "-//W3C//DTD SVG 1.1//EN" "http://www.w3.org/Graphics/SVG/1.1/DTD/svg11.dtd"><svg xmlns="http://www.w3.org/2000/svg"><rect width="1" height="1"/></svg>`,
		"style-element": `<svg xmlns="http://www.w3.org/2000/svg"><style>.a{fill:red}</style><rect class="a" width="1" height="1"/></svg>`,
		"prefixed":      `<svg:svg xmlns:svg="http://www.w3.org/2000/svg"><svg:rect width="1" height="1"/></svg:svg>`,
		"units":         `<svg xmlns="http://www.w3.org/2000/svg" width="1em" height="1em"><rect width="1" height="1"/></svg>`,
		"entities":      `<svg xmlns="http://www.w3.org/2000/svg"><text>&nbsp;&copy;</text></svg>`,
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			manager := testImageManager(t)
			saved, err := manager.SaveImageUpload(name+".svg", bytes.NewBufferString(payload), int64(len(payload)))
			if err != nil {
				t.Fatalf("SaveImageUpload returned error: %v", err)
			}
			full := filepath.Join(manager.UploadRoot(), filepath.FromSlash(saved.Path))
			servedType := strings.ToLower(DetectContentType(full))
			if !strings.HasPrefix(servedType, "image/svg") {
				t.Fatalf("served content type = %q, want image/svg+xml", servedType)
			}
		})
	}
}
