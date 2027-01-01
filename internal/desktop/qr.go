package desktop

import (
	"image"
	"image/color"
	"image/draw"
)

// 使用 go-qrcode 给出的真实点阵。保留四模块白边、所有采样中心以及相邻深色块
// 之间的连线，只将轮廓露在外面的拐角绘成圆弧。生成时放大，显示时统一抗锯齿。
func roundedQR(cells [][]bool) *image.RGBA {
	const pitch = 16
	const margin = 4
	n := len(cells)
	size := n * pitch
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	paper := color.RGBA{255, 255, 255, 255}
	ink := color.RGBA{12, 24, 52, 255}
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	// 四个圆角按左上、右上、左下、右下排列。
	square := func(x, y, width, radius int, c, bg color.RGBA, curve [4]bool) {
		x, y, width = x*pitch, y*pitch, width*pitch
		draw.Draw(img, image.Rect(x, y, x+width, y+width), image.NewUniform(c), image.Point{}, draw.Src)
		for dy := 0; dy < radius; dy++ {
			for dx := 0; dx < radius; dx++ {
				a, b := 2*(radius-dx)-1, 2*(radius-dy)-1
				if a*a+b*b <= 4*radius*radius {
					break
				}
				if curve[0] {
					img.SetRGBA(x+dx, y+dy, bg)
				}
				if curve[1] {
					img.SetRGBA(x+width-1-dx, y+dy, bg)
				}
				if curve[2] {
					img.SetRGBA(x+dx, y+width-1-dy, bg)
				}
				if curve[3] {
					img.SetRGBA(x+width-1-dx, y+width-1-dy, bg)
				}
			}
		}
	}
	last := n - margin - 7
	for y := margin; y < n-margin; y++ {
		for x := margin; x < n-margin; x++ {
			if !cells[y][x] {
				continue
			}
			if (y < margin+7 && (x < margin+7 || x >= last)) || (x < margin+7 && y >= last) {
				continue
			}
			left, right := !cells[y][x-1], !cells[y][x+1]
			up, down := !cells[y-1][x], !cells[y+1][x]
			square(x, y, 1, 5, ink, paper, [4]bool{left && up, right && up, left && down, right && down})
		}
	}
	// 三个定位框仍按标准的 7、5、3 模块同心绘制，水平、竖直扫描比例不变。
	all := [4]bool{true, true, true, true}
	for _, o := range []image.Point{{margin, margin}, {last, margin}, {margin, last}} {
		square(o.X, o.Y, 7, 22, ink, paper, all)
		square(o.X+1, o.Y+1, 5, 15, paper, ink, all)
		square(o.X+2, o.Y+2, 3, 11, ink, paper, all)
	}
	return img
}
