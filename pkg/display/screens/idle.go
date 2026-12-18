package screens

import (
	"time"

	gogui "github.com/go-gui-org/go-gui/gui"

	"github.com/ygelfand/libcountertop/pkg/display/clockview"
	"github.com/ygelfand/libcountertop/pkg/display/dashboard"
	"github.com/ygelfand/libcountertop/pkg/display/idleview"
	"github.com/ygelfand/libcountertop/pkg/display/photoframe"
	"github.com/ygelfand/libcountertop/pkg/display/theme"
	"github.com/ygelfand/libcountertop/pkg/display/ui"
	"github.com/ygelfand/libcountertop/pkg/display/visual"
	"github.com/ygelfand/libcountertop/pkg/display/visualview"
	"github.com/ygelfand/libcountertop/pkg/display/widgets"
	"github.com/ygelfand/libcountertop/pkg/settings/schema"
)

const (
	backingPad = 0.05
	shadeMix   = 0.6
	shadeSoft  = 0.08
)

func (a *App) idleScreen(v *idleview.View) *Screen {
	return &Screen{
		Clear: true,
		View:  v,
		Build: func(w *gogui.Window) gogui.View { return a.idle(w, v) },
	}
}

func (a *App) idle(w *gogui.Window, v *idleview.View) gogui.View {
	if a.o.Tessera != nil {
		a.o.Tessera.Rested()
	}
	vw, vh := w.WindowSize()
	wake := func(e gogui.EventCtx) {
		a.o.Shell.Remove(v)
		e.Consume()
		e.Window.InvalidateLayout()
	}
	night := v.Night()
	if l := a.o.Lovelace; l != nil {
		if a.o.Settings().Idle.Saver != schema.SaverLovelace || night.Quiet() {
			l.Wake()
		} else {
			v.Close()
			whole := ui.Rect{W: vw, H: vh}
			page := l.Rest()
			a.homeDrawn = page == l.Home
			return gogui.Column(gogui.ContainerCfg{
				ID:      "idle",
				Sizing:  gogui.FillFill,
				Padding: gogui.NoPadding,
				Content: []gogui.View{
					widgets.Placed(whole, page.Saver(whole, func() { a.o.Shell.Remove(v) })),
				},
			})
		}
	}
	if f := a.o.Firmware; f != nil && f.On() && f.Rests() && a.o.Settings().Idle.Tessera() &&
		!night.Quiet() {
		v.Close()
		return gogui.Column(gogui.ContainerCfg{
			ID:      "idle",
			Sizing:  gogui.FillFill,
			Padding: gogui.NoPadding,
			Content: []gogui.View{
				widgets.Placed(
					ui.Rect{W: vw, H: vh},
					f.Saver(ui.Rect{W: vw, H: vh}, func() { a.o.Shell.Remove(v) }),
				),
			},
		})
	}
	if a.o.Tessera != nil && a.o.Home.Tessera() && !a.o.Home.Firmware() &&
		a.o.Settings().Idle.Tessera() && !night.Quiet() {
		if layers := a.o.Tessera.Saver(w, ui.Rect{W: vw, H: vh}); layers != nil {
			v.Close()
			return gogui.Column(gogui.ContainerCfg{
				ID:      "idle",
				Sizing:  gogui.FillFill,
				Padding: gogui.NoPadding,
				Content: layers,
				OnClick: wake,
			})
		}
	}
	cfg := a.o.Settings()
	idle := idleview.Dark(cfg.Idle, cfg.Clock.Face, night)
	pal := a.ui.Palette()
	var layers []gogui.View
	if idle.First.Photos() && idle.Second.Photos() && a.o.Poster != nil && a.o.Poster.Shows() {
		look := a.o.Poster.Look(pal.Background)
		if look.Fit == idle.PhotoFit && look.Change == idle.PhotoChange && look.Span == idle.PhotoEvery.After() {
			layers = a.photoPair(w, vw, vh, 0, pal.Background, cfg.Weather.Idle)
		}
	}
	shared := a.pairDrawn
	slots := v.Keep(vw, vh, shared)
	areas := idleview.Areas(vw, vh, len(slots))
	spot := v.Spot(idle, time.Now())
	box := dashboard.Place(spot.At, spot.Align, idle.Size, vw, vh)

	whole := ui.Rect{W: vw, H: vh}
	if len(slots) == 0 && (night.Quiet() || !a.paper(whole, pal.Background)) {
		layers = append(layers, widgets.Placed(whole, a.ground(pal.Background)))
	}
	for n, slot := range slots {
		if shared || !slot.Photos() {
			continue
		}
		area := areas[n]
		look := photoframe.Look{
			Back:   pal.Background,
			Fit:    idle.PhotoFit,
			Change: idle.PhotoChange,
			Span:   idle.PhotoEvery.After(),
		}
		if !v.Photo(n, area, look) {
			layers = append(layers, widgets.Placed(area, a.ground(pal.Background)))
			continue
		}
		if night.Quiet() {
			continue
		}
		if pic, ok := v.Frame(n).Showing(); ok {
			if text := photoCaption(pic.Place, pic.Taken); text != "" {
				layers = append(layers, captionLayer(w, area, text, cfg.Weather.Idle && n == len(slots)-1))
			}
		}
	}
	if face, ok := clockview.Of(idle.Face); ok {
		r := idleview.Reading(
			idleview.Settings{Screen: cfg.Screen, Clock: cfg.Clock, Idle: idle},
			time.Now(),
		)
		tones := make([]visual.Traits, len(slots))
		for n, slot := range slots {
			tones[n] = visual.Kind(slot.Kind).Traits()
		}
		for _, p := range idleview.Pieces(pal, tones, areas, box) {
			r.Behind = a.behind(idle.Backing, box, p.Palette)
			clock := photoOverlay(box.W, box.H, cfg.Clock.Ink.Over(p.Palette),
				!night.Quiet() && idle.First.Photos() && face.Name == "plain",
				func(ink theme.Theme) gogui.View { return face.Draw(w, box, r, ink) })
			if p.Clip.W == 0 {
				layers = append(layers, widgets.Placed(box, clock))
				continue
			}
			inner := ui.Rect{X: box.X - p.Clip.X, Y: box.Y - p.Clip.Y, W: box.W, H: box.H}
			layers = append(layers, widgets.Placed(p.Clip, gogui.Column(gogui.ContainerCfg{
				Sizing:  gogui.FillFill,
				Padding: gogui.NoPadding,
				Clip:    true,
				Content: []gogui.View{widgets.Placed(inner, clock)},
			})))
		}
	}
	if r, ok := a.o.Forecast.Now(); (ok || a.weather.Alerting()) && cfg.Weather.Idle &&
		!night.Quiet() {
		layout := cfg.Weather.SaverLayout()
		layers = append(layers, photoOverlay(vw, vh, pal,
			idle.First.Photos() && layout.Look == schema.WeatherCompact && !a.weather.Alerting(),
			func(ink theme.Theme) gogui.View { return a.weather.Layer(w, r, layout, vw, vh, 0, ink) }))
	}
	for n, slot := range slots {
		if slot.Photos() {
			page := v.Page
			if shared {
				page = a.o.Poster.Page
			}
			layers = append(layers, photoframe.Taps(areas[n], func(forward bool) { page(n, forward) })...)
		}
	}
	return gogui.Column(gogui.ContainerCfg{
		ID:      "idle",
		Sizing:  gogui.FillFill,
		Padding: gogui.NoPadding,
		Content: layers,
		OnClick: wake,
	})
}

func photoOverlay(width, height int, ink theme.Theme, overPhoto bool, draw func(theme.Theme) gogui.View) gogui.View {
	if !overPhoto {
		return draw(ink)
	}
	shadow := theme.Color{R: 12, G: 16, B: 20}
	ink.Text, ink.Muted = shadow, shadow
	behind := draw(ink)
	ink.Text, ink.Muted = widgets.White, widgets.White
	return stack([]gogui.View{
		widgets.Placed(ui.Rect{X: 1, Y: 2, W: width, H: height}, behind),
		widgets.Placed(ui.Rect{W: width, H: height}, draw(ink)),
	})
}

func photoCaption(place string, taken time.Time) string {
	if taken.IsZero() {
		return place
	}
	date := taken.Format("2 Jan 2006")
	if place == "" {
		return date
	}
	return place + " · " + date
}

func captionLayer(w *gogui.Window, area ui.Rect, text string, weather bool) gogui.View {
	size := float32(min(area.W, area.H)) * 0.04
	if weather {
		area.W -= int(8 * size)
	}
	style := gogui.CurrentTheme().Cfg.TextStyleDef
	style.Color = gogui.RGB(250, 251, 252)
	style.Size = clockview.Fitted(w, text, style, float32(area.W)-2*size, size)
	shadow := style
	shadow.Color = gogui.RGBA(12, 16, 20, 210)
	inset := int(size)
	line := ui.Rect{X: inset, Y: inset, W: area.W - 2*inset, H: 2 * inset}
	behind := line
	behind.X++
	behind.Y += 2
	return widgets.Placed(area, gogui.Column(gogui.ContainerCfg{
		Sizing:  gogui.FillFill,
		Padding: gogui.NoPadding,
		Content: []gogui.View{
			widgets.Placed(behind, gogui.Label(text, shadow)),
			widgets.Placed(line, gogui.Label(text, style)),
		},
	}))
}

func (a *App) visualScreen(v *visualview.View) *Screen {
	return &Screen{
		Clear: true,
		View:  v,
		Build: func(w *gogui.Window) gogui.View {
			vw, vh := w.WindowSize()
			v.Keep(vw, vh)
			return gogui.Column(gogui.ContainerCfg{
				ID:      "visual",
				Sizing:  gogui.FillFill,
				Padding: gogui.NoPadding,
				OnClick: func(e gogui.EventCtx) {
					e.Consume()
					if !v.Tap() {
						a.o.Shell.Remove(v)
					}
					e.Window.InvalidateLayout()
				},
			})
		},
	}
}

func (a *App) paper(area ui.Rect, bg theme.Color) bool {
	if a.wallpaper == nil || !a.o.Poster.Shows() {
		return false
	}
	look := a.o.Poster.Look(bg)
	if !a.wallpaper.Keep(area, look) {
		return false
	}
	a.papering = true
	a.papered.Store(true)
	return true
}

func (a *App) around(hole ui.Rect, vw, vh int, bg theme.Color) []gogui.View {
	bands := []ui.Rect{
		{W: vw, H: hole.Y},
		{Y: hole.Y + hole.H, W: vw, H: vh - hole.Y - hole.H},
		{Y: hole.Y, W: hole.X, H: hole.H},
		{X: hole.X + hole.W, Y: hole.Y, W: vw - hole.X - hole.W, H: hole.H},
	}
	out := make([]gogui.View, 0, len(bands))
	for _, b := range bands {
		if b.W > 0 && b.H > 0 {
			out = append(out, widgets.Placed(b, a.ground(bg)))
		}
	}
	return out
}

func (a *App) ground(bg theme.Color) gogui.View {
	return gogui.Column(gogui.ContainerCfg{
		Sizing:  gogui.FillFill,
		Padding: gogui.NoPadding,
		Color:   widgets.Color(bg),
	})
}

func (a *App) behind(
	b schema.Backing,
	box ui.Rect,
	pal theme.Theme,
) func(*gogui.ContainerCfg) {
	side := float32(min(box.W, box.H))
	pad := gogui.PadAll(side * backingPad)
	switch b {
	case schema.BackingShade:
		shade := widgets.Color(pal.Background).WithOpacity(shadeMix)
		return func(cfg *gogui.ContainerCfg) {
			cfg.Padding, cfg.Color, cfg.Radius = pad, shade, gogui.RadiusLarge
			cfg.Shadow = &gogui.BoxShadow{Color: shade, BlurRadius: side * shadeSoft}
		}
	case schema.BackingCard:
		return func(cfg *gogui.ContainerCfg) {
			*cfg = a.ui.Toolkit.Panel(*cfg)
			cfg.Padding = pad
		}
	}
	return nil
}

func (a *App) seeThrough(on bool) {
	a.mu.Lock()
	r := a.r
	a.mu.Unlock()
	if r == nil {
		return
	}
	if on {
		r.SetClear(&gogui.ColorTransparent)
	} else {
		r.SetClear(nil)
	}
}
