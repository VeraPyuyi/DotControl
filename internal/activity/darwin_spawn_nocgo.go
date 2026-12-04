//go:build darwin && !cgo

package activity

import "os"

// Without cgo the helper stays a plain child; TCC then judges the parent.
func spawnHelper(helper string) (*os.Process, *os.File, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return nil, nil, err
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		r.Close()
		w.Close()
		return nil, nil, err
	}
	defer devnull.Close()
	p, err := os.StartProcess(helper, []string{helper}, &os.ProcAttr{Files: []*os.File{devnull, w, devnull}})
	_ = w.Close()
	if err != nil {
		_ = r.Close()
		return nil, nil, err
	}
	return p, r, nil
}
