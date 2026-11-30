//go:build server || ios || !(darwin || windows || linux || android)

package updates

// NewInstaller returns nothing where the app has no updates of its own: the server, updated on the machine it runs
// on, and iOS, whose app comes from its store.
func NewInstaller() Installer { return nil }
