//go:build !darwin && !linux

package instance

// acquire does nothing on platforms without flock, the caller then simply runs
// without the single instance guarantee.
func acquire() (func(), error) {
	return func() {}, nil
}
