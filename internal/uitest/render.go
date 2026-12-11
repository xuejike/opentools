// render.go 按 design-spec.json 确定性渲染参考图（PNG），
// 供像素兜底比对与 HTML 报告底图。不依赖 OpenPencil 运行时或 Figma 导出。
//
// 渲染能力：frame/rectangle 填充（含 alpha/圆角/描边）、text 文本绘制。
// 字体回退：Latin → Segoe UI、CJK → 微软雅黑，粗体用对应 bold 字体。
// 字形不追求与设计 100% 一致（Non-Goal），像素比对时按文本 bbox 遮罩。
package uitest

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// RenderDesign 渲染单个画板为参考图。
func RenderDesign(ab *DesignArtboard) (image.Image, error) {
	w, h := int(math.Round(ab.Width)), int(math.Round(ab.Height))
	if w <= 0 || h <= 0 {
		return nil, fmt.Errorf("画板 %s 尺寸无效: %dx%d", ab.ID, w, h)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	// 画板背景
	bg := fillToColor(ab.Root.Fill, color.RGBA{255, 255, 255, 255})
	drawRect(img, img.Bounds(), bg)
	if ab.Root.Fill != nil && ab.Root.CornerRadius > 0 {
		// 根节点圆角
		drawRoundedRect(img, img.Bounds(), bg, int(math.Round(ab.Root.CornerRadius)))
	}
	renderNode(img, ab.Root)
	return img, nil
}

// RenderDesignToFile 渲染画板并保存为 PNG。
func RenderDesignToFile(path string, ab *DesignArtboard) error {
	img, err := RenderDesign(ab)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	return SaveImage(img, path)
}

// renderNode 递归渲染节点到图像。
func renderNode(img *image.RGBA, n *DesignNode) {
	b := image.Rect(int(math.Round(n.X)), int(math.Round(n.Y)),
		int(math.Round(n.X+n.Width)), int(math.Round(n.Y+n.Height)))

	// 填充：text 节点不画背景（fill 是文本颜色）
	if n.Fill != nil && n.Type != "text" {
		c := fillToColor(n.Fill, color.RGBA{})
		if n.CornerRadius > 0 {
			drawRoundedRect(img, b, c, int(math.Round(n.CornerRadius)))
		} else {
			drawRect(img, b, c)
		}
	}

	// 描边
	if n.Stroke != nil && n.Stroke.Thickness.Value > 0 {
		sc := strokeToColor(n.Stroke)
		t := int(math.Round(n.Stroke.Thickness.Value))
		if t < 1 {
			t = 1
		}
		if n.CornerRadius > 0 {
			drawRoundedStroke(img, b, sc, t, int(math.Round(n.CornerRadius)))
		} else {
			drawStroke(img, b, sc, t)
		}
	}

	// 文本：text 节点的 fill 是文本颜色
	if n.Type == "text" && n.Content.Plain() != "" {
		drawText(img, n)
	}

	// 子节点
	for _, c := range n.Children {
		renderNode(img, c)
	}
}

// fillToColor 把 DesignFill 转为 color.Color。
func fillToColor(f *DesignFill, def color.RGBA) color.RGBA {
	if f == nil || f.Color == "" {
		return def
	}
	c, err := ParseHexColor(f.Color)
	if err != nil {
		return def
	}
	c.A = uint8(math.Round(f.Alpha * 255))
	return c
}

// strokeToColor 把 DesignStroke 转为 color.Color。
func strokeToColor(s *DesignStroke) color.RGBA {
	c, err := ParseHexColor(s.Color)
	if err != nil {
		return color.RGBA{}
	}
	c.A = uint8(math.Round(s.Alpha * 255))
	return c
}

// drawRect 填充矩形（支持 alpha 合成）。
func drawRect(img *image.RGBA, r image.Rectangle, c color.RGBA) {
	r = r.Intersect(img.Bounds())
	if r.Empty() {
		return
	}
	if c.A == 255 {
		draw.Draw(img, r, &image.Uniform{c}, image.Point{}, draw.Src)
		return
	}
	// alpha 合成
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			img.Set(x, y, alphaBlend(c, img.RGBAAt(x, y)))
		}
	}
}

// drawStroke 描边矩形。
func drawStroke(img *image.RGBA, r image.Rectangle, c color.RGBA, t int) {
	// 上
	drawRect(img, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+t), c)
	// 下
	drawRect(img, image.Rect(r.Min.X, r.Max.Y-t, r.Max.X, r.Max.Y), c)
	// 左
	drawRect(img, image.Rect(r.Min.X, r.Min.Y+t, r.Min.X+t, r.Max.Y-t), c)
	// 右
	drawRect(img, image.Rect(r.Max.X-t, r.Min.Y+t, r.Max.X, r.Max.Y-t), c)
}

// drawRoundedRect 圆角矩形填充（逐像素判定）。
func drawRoundedRect(img *image.RGBA, r image.Rectangle, c color.RGBA, radius int) {
	r = r.Intersect(img.Bounds())
	if r.Empty() || radius <= 0 {
		drawRect(img, r, c)
		return
	}
	r2 := float64(radius) * float64(radius)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if inRoundedRect(x, y, r, radius, r2) {
				img.Set(x, y, alphaBlend(c, img.RGBAAt(x, y)))
			}
		}
	}
}

// drawRoundedStroke 圆角矩形描边。
func drawRoundedStroke(img *image.RGBA, r image.Rectangle, c color.RGBA, t, radius int) {
	r = r.Intersect(img.Bounds())
	if r.Empty() {
		return
	}
	outerR := radius
	innerR := radius - t
	if innerR < 0 {
		innerR = 0
	}
	outerR2 := float64(outerR) * float64(outerR)
	innerR2 := float64(innerR) * float64(innerR)
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			in := inRoundedRect(x, y, r, outerR, outerR2)
			out := inRoundedRect(x, y, r.Inset(t), innerR, innerR2)
			if in && !out {
				img.Set(x, y, alphaBlend(c, img.RGBAAt(x, y)))
			}
		}
	}
}

// inRoundedRect 判断 (x,y) 是否在圆角矩形内。
func inRoundedRect(x, y int, r image.Rectangle, radius int, r2 float64) bool {
	// 检查四个圆角区域
	corners := [][2]int{
		{r.Min.X + radius, r.Min.Y + radius}, // 左上
		{r.Max.X - radius - 1, r.Min.Y + radius}, // 右上
		{r.Min.X + radius, r.Max.Y - radius - 1}, // 左下
		{r.Max.X - radius - 1, r.Max.Y - radius - 1}, // 右下
	}
	for _, cn := range corners {
		dx := x - cn[0]
		dy := y - cn[1]
		// 只在圆角象限内检查
		inQuadrant := false
		switch {
		case x < cn[0] && y < cn[1]: // 左上
			inQuadrant = true
		case x > cn[0] && y < cn[1]: // 右上
			inQuadrant = true
		case x < cn[0] && y > cn[1]: // 左下
			inQuadrant = true
		case x > cn[0] && y > cn[1]: // 右下
			inQuadrant = true
		}
		if inQuadrant && float64(dx*dx+dy*dy) > r2 {
			return false
		}
	}
	return true
}

// alphaBlend 源色覆盖目标色（Porter-Duff SrcOver）。
func alphaBlend(src, dst color.RGBA) color.RGBA {
	if src.A == 255 {
		return src
	}
	if src.A == 0 {
		return dst
	}
	sa := float64(src.A) / 255
	da := float64(dst.A) / 255
	outA := sa + da*(1-sa)
	if outA == 0 {
		return color.RGBA{}
	}
	r := (float64(src.R)*sa + float64(dst.R)*da*(1-sa)) / outA
	g := (float64(src.G)*sa + float64(dst.G)*da*(1-sa)) / outA
	b := (float64(src.B)*sa + float64(dst.B)*da*(1-sa)) / outA
	return color.RGBA{uint8(math.Round(r)), uint8(math.Round(g)), uint8(math.Round(b)), uint8(math.Round(outA * 255))}
}

// ---------- 文本渲染 ----------

// 字体缓存
var (
	fontRegular  *opentype.Font
	fontBold     *opentype.Font
	fontCJK      *opentype.Font
	fontCJKBold  *opentype.Font
	fontsLoaded  bool
	fontsLoadErr error
)

func loadFonts() error {
	if fontsLoaded {
		return fontsLoadErr
	}
	fontsLoaded = true

	// Go 内置字体作为 Latin 回退
	var err error
	fontRegular, err = opentype.Parse(goregular.TTF)
	if err != nil {
		fontsLoadErr = fmt.Errorf("解析 Go Regular 字体: %w", err)
		return fontsLoadErr
	}

	// 尝试加载 Segoe UI
	segoe, err := os.ReadFile(`C:\Windows\Fonts\segoeui.ttf`)
	if err == nil {
		if f, err2 := opentype.Parse(segoe); err2 == nil {
			fontRegular = f
		}
	}
	segoeB, err := os.ReadFile(`C:\Windows\Fonts\segoeuib.ttf`)
	if err == nil {
		if f, err2 := opentype.Parse(segoeB); err2 == nil {
			fontBold = f
		}
	}

	// 尝试加载微软雅黑（CJK）
	msyh, err := os.ReadFile(`C:\Windows\Fonts\msyh.ttc`)
	if err == nil {
		if col, err2 := opentype.ParseCollection(msyh); err2 == nil {
			if f, err3 := col.Font(0); err3 == nil {
				fontCJK = f
			}
		}
	}
	msyhbd, err := os.ReadFile(`C:\Windows\Fonts\msyhbd.ttc`)
	if err == nil {
		if col, err2 := opentype.ParseCollection(msyhbd); err2 == nil {
			if f, err3 := col.Font(0); err3 == nil {
				fontCJKBold = f
			}
		}
	}
	return nil
}

// pickFont 根据文本内容与粗体选择字体。
func pickFont(text string, weight int) *opentype.Font {
	if err := loadFonts(); err != nil {
		return nil
	}
	hasCJK := false
	for _, r := range text {
		if r >= 0x4E00 && r <= 0x9FFF || r >= 0x3000 && r <= 0x303F {
			hasCJK = true
			break
		}
	}
	bold := weight >= 600
	if hasCJK {
		if bold && fontCJKBold != nil {
			return fontCJKBold
		}
		if fontCJK != nil {
			return fontCJK
		}
	}
	if bold && fontBold != nil {
		return fontBold
	}
	return fontRegular
}

// drawText 在节点 bbox 内绘制文本。
func drawText(img *image.RGBA, n *DesignNode) {
	text := n.Content.Plain()
	if text == "" {
		return
	}
	f := pickFont(text, n.Font.Weight)
	if f == nil {
		return
	}
	size := n.Font.Size
	if size <= 0 {
		size = 14
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return
	}
	d := &font.Drawer{
		Dst:  img,
		Src:  &image.Uniform{color.RGBA{0, 0, 0, 255}},
		Face: face,
	}

	// 文本颜色：text 节点的 fill 就是文本颜色
	textColor := color.RGBA{0, 0, 0, 255}
	if n.Fill != nil && n.Fill.Color != "" {
		if c, err := ParseHexColor(n.Fill.Color); err == nil {
			textColor = c
			textColor.A = uint8(math.Round(n.Fill.Alpha * 255))
		}
	}
	d.Src = &image.Uniform{textColor}

	// 文本位置：n.X, n.Y 是节点左上角，基线 y = n.Y + fontSize
	tx := int(math.Round(n.X))
	ty := int(math.Round(n.Y + size))

	// 对齐
	align := "left"
	if n.Font != nil {
		align = n.Font.Align
	}
	if align == "center" || align == "right" {
		adv := font.MeasureString(d.Face, text)
		advPx := int(adv.Ceil()) >> 6
		if align == "center" {
			tx = int(math.Round(n.X + (n.Width-float64(advPx))/2))
		} else {
			tx = int(math.Round(n.X + n.Width - float64(advPx)))
		}
	}

	d.Dot = fixed.Point26_6{X: fixed.I(tx), Y: fixed.I(ty)}
	d.DrawString(text)
}
