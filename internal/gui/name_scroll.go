package gui

import "time"

type nameScroll struct {
	path, title string
	started     time.Time
}

func (n *nameScroll) selectFile(d demo, visible bool, now time.Time) {
	if visible && d.real && d.focus == 1 && !d.expanded && d.selectedVisible() {
		files := d.fileItems(d.rows[d.console])
		if d.game < len(files) {
			file := files[d.game]
			if n.path != file.path || n.title != file.title || n.started.IsZero() {
				*n = nameScroll{file.path, file.title, now}
			}
			return
		}
	}
	*n = nameScroll{}
}

// offset moves in whole pixels so the bitmap remains sharp.
func (n nameScroll) offset(distance int32, elapsed time.Duration) int32 {
	const pause = 800 * time.Millisecond
	const perPixel = 40 * time.Millisecond
	elapsed -= pause
	if n.started.IsZero() || distance <= 0 || elapsed <= 0 {
		return 0
	}
	travel := time.Duration(distance) * perPixel
	if elapsed < travel {
		return int32(elapsed / perPixel)
	}
	if elapsed < travel+pause {
		return distance
	}
	return max(0, distance-int32((elapsed-travel-pause)/perPixel))
}
