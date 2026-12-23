package overlay

import (
	"mljr-web/ui/basecoat"
	"mljr-web/ui/token"

	g "maragu.dev/gomponents"
)

type ModalProps struct {
	ID          string     // dialog id, unique per page (default "modal")
	Trigger     string     // label of the button that opens the modal (default "Open")
	Size        token.Size // sm | md (default) | lg
	Title       string
	Description string
	Footer      g.Node
	Attrs       []g.Node
}

// Modal renders a trigger button and a native modal <dialog> (Basecoat):
// focus moves in, Escape and a backdrop click close it, focus returns to the
// trigger. The page needs basecoat scripts only for tabs/menus, not for this.
func Modal(p ModalProps, body ...g.Node) g.Node {
	if p.ID == "" {
		p.ID = "modal"
	}
	if p.Trigger == "" {
		p.Trigger = "Open"
	}
	return basecoat.Dialog(basecoat.DialogProps{
		ID: p.ID, Trigger: p.Trigger, Title: p.Title, Description: p.Description,
		Size: string(p.Size), Attrs: p.Attrs,
	}, g.Group(body), p.Footer)
}
