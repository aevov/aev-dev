package inference

import "github.com/pocketbase/pocketbase"

// GetApp returns the PocketBase app instance
func (e *Engine) GetApp() *pocketbase.PocketBase {
	return e.app
}
