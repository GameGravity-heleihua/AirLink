package cast

import "fmt"

// 屏幕、实际共享区域和解码帧可能不同。例如投单个应用或编码器对齐时。
type Pixels struct{ Width, Height int }

func (p Pixels) Known() bool {
	return min(p.Width, p.Height) >= 16 && max(p.Width, p.Height) <= 16384
}
func (p Pixels) String() string {
	if !p.Known() {
		return ""
	}
	return fmt.Sprintf("%d × %d", p.Width, p.Height)
}
func (p Pixels) OrientedLike(width, height int) Pixels {
	if width > 0 && height > 0 && width != height && (p.Width > p.Height) != (width > height) {
		return Pixels{p.Height, p.Width}
	}
	return p
}

type DisplayInfo struct {
	Panel   Pixels // 当前显示模式的物理尺寸
	Capture Pixels // 编码和缩放前，系统允许共享的实际区域
}
