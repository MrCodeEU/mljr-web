//go:build showcase

package overlay

import (
	"mljr-web/ui/registry"

	g "maragu.dev/gomponents"
)

func init() {
	registry.Register(&registry.Component{
		Slug: "lightbox", Name: "Lightbox", Category: "overlay",
		PreviewHeight: "520px",
		Summary:       "Full-screen image viewer. Click thumbnail to open, ←/→ keys navigate, click backdrop or × to close.",
		Code: `overlay.Lightbox(overlay.LightboxProps{
    ID:      "gallery",
    Columns: 3,
    Images: []overlay.LightboxImage{
        {Src: "/img/photo1.jpg", Thumb: "/img/photo1-sm.jpg", Alt: "Photo 1", Caption: "Caption 1"},
    },
})`,
		Render: func(p map[string]string) g.Node {
			imgs := []LightboxImage{
				{Src: "/static/sample/scene-1.svg", Thumb: "/static/sample/scene-1.svg", Alt: "Mountain lake", Caption: "Mountain lake at dawn"},
				{Src: "/static/sample/scene-2.svg", Thumb: "/static/sample/scene-2.svg", Alt: "Forest path", Caption: "Forest path in autumn"},
				{Src: "/static/sample/scene-3.svg", Thumb: "/static/sample/scene-3.svg", Alt: "City skyline", Caption: "City skyline at night"},
				{Src: "/static/sample/scene-4.svg", Thumb: "/static/sample/scene-4.svg", Alt: "Abstract art", Caption: "Abstract composition"},
				{Src: "/static/sample/scene-5.svg", Thumb: "/static/sample/scene-5.svg", Alt: "Coastline", Caption: "Coastline at sunset"},
				{Src: "/static/sample/scene-6.svg", Thumb: "/static/sample/scene-6.svg", Alt: "Architecture", Caption: "Modern architecture"},
			}
			return Lightbox(LightboxProps{
				ID:        "demo-lb",
				Images:    imgs,
				Columns:   3,
				ThumbSize: "140px",
			})
		},
	})
}
