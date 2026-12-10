package ui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	appTheme "barbershop-desktop/theme"
	"barbershop-desktop/api"
	"barbershop-desktop/toast"

	"barbershop-desktop/connectivity"
)

const appTitle = "Barber Shop"

// fgSeparator es una línea de 1px que usa el color de primer plano del tema
// (blanco en oscuro, negro en claro) y se refresca al alternar el tema.
type fgSeparator struct {
	widget.BaseWidget
	rect *canvas.Rectangle
}

func newFgSeparator() *fgSeparator {
	s := &fgSeparator{rect: canvas.NewRectangle(theme.ForegroundColor())}
	s.ExtendBaseWidget(s)
	return s
}

func (s *fgSeparator) CreateRenderer() fyne.WidgetRenderer {
	s.rect.FillColor = theme.ForegroundColor()
	return &fgSeparatorRenderer{s: s}
}

type fgSeparatorRenderer struct{ s *fgSeparator }

func (r *fgSeparatorRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.s.rect} }
func (r *fgSeparatorRenderer) Destroy()                     {}
func (r *fgSeparatorRenderer) Layout(size fyne.Size) {
	r.s.rect.Resize(fyne.NewSize(size.Width, 1))
}
func (r *fgSeparatorRenderer) MinSize() fyne.Size { return fyne.NewSize(0, 1) }
func (r *fgSeparatorRenderer) Refresh() {
	r.s.rect.FillColor = theme.ForegroundColor()
	r.s.rect.Refresh()
}

// translucentRect es un rectángulo que llena su contenedor con el color de fondo
// del tema al 70% de opacidad, dejando ver el SVG de fondo por detrás.
type translucentRect struct {
	widget.BaseWidget
	rect *canvas.Rectangle
}

func translucentBgColor() color.Color {
	bg := theme.BackgroundColor()
	r, g, b, _ := bg.RGBA()
	return color.NRGBA{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8), 0xB2} // 0xB2 ≈ 70%
}

func newTranslucentRect() *translucentRect {
	s := &translucentRect{rect: canvas.NewRectangle(translucentBgColor())}
	s.ExtendBaseWidget(s)
	return s
}

func (s *translucentRect) CreateRenderer() fyne.WidgetRenderer {
	s.rect.FillColor = translucentBgColor()
	return &translucentRectRenderer{s: s}
}

type translucentRectRenderer struct{ s *translucentRect }

func (r *translucentRectRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.s.rect} }
func (r *translucentRectRenderer) Destroy()                     {}
func (r *translucentRectRenderer) Layout(size fyne.Size)        { r.s.rect.Resize(size) }
func (r *translucentRectRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *translucentRectRenderer) Refresh() {
	r.s.rect.FillColor = translucentBgColor()
	r.s.rect.Refresh()
}

// waveTint devuelve el color hex dado con la opacidad indicada (0-255).
func waveTint(hex string, alpha uint8) color.Color {
	r, g, b := hexToRGB(hex)
	return color.NRGBA{R: r, G: g, B: b, A: alpha}
}

// wave2Color devuelve el color de la línea de onda 2 con 30% de opacidad.
func wave2Color(pm *appTheme.PaletteManager) color.Color {
	return waveTint(pm.Wave2(), 0x4D) // 0x4D ≈ 30%
}

// wave1Color devuelve el color de la línea de onda 1 con 30% de opacidad.
func wave1Color(pm *appTheme.PaletteManager) color.Color {
	return waveTint(pm.Wave1(), 0x4D) // 0x4D ≈ 30%
}

// moduleButton es la opción del panel izquierdo: la seleccionada se tiñe con
// el color de la línea de onda 1 al 30% y lleva borde de onda 1 al 100%;
// el hover se tiñe con el de la onda 2 al 30%.
type moduleButton struct {
	widget.BaseWidget
	pm       *appTheme.PaletteManager
	text     *widget.Label
	bg       *canvas.Rectangle
	onTap    func()
	selected bool
	hovered  bool
}

func newModuleButton(name string, pm *appTheme.PaletteManager, onTap func()) *moduleButton {
	bg := canvas.NewRectangle(color.Transparent)
	bg.StrokeWidth = 2
	b := &moduleButton{
		pm:    pm,
		text:  widget.NewLabel(name),
		bg:    bg,
		onTap: onTap,
	}
	b.ExtendBaseWidget(b)
	return b
}

func (b *moduleButton) tint() color.Color {
	if b.hovered {
		return wave2Color(b.pm)
	}
	if b.selected {
		return wave1Color(b.pm)
	}
	return color.Transparent
}

// borderColor devuelve el borde de la opción seleccionada: color de la
// línea de onda 1 al 100%.
func (b *moduleButton) borderColor() color.Color {
	if b.selected {
		return waveTint(b.pm.Wave1(), 0xFF)
	}
	return color.Transparent
}

func (b *moduleButton) updateTint() {
	b.bg.FillColor = b.tint()
	b.bg.StrokeColor = b.borderColor()
	b.bg.Refresh()
}

// SetSelected marca o desmarca la opción como seleccionada.
func (b *moduleButton) SetSelected(sel bool) {
	b.selected = sel
	b.updateTint()
}

func (b *moduleButton) CreateRenderer() fyne.WidgetRenderer {
	return &moduleButtonRenderer{b: b}
}

func (b *moduleButton) Tapped(_ *fyne.PointEvent) {
	if b.onTap != nil {
		b.onTap()
	}
}

func (b *moduleButton) MouseIn(_ *desktop.MouseEvent)  { b.hovered = true; b.updateTint() }
func (b *moduleButton) MouseOut()                       { b.hovered = false; b.updateTint() }
func (b *moduleButton) MouseMoved(_ *desktop.MouseEvent) {}

type moduleButtonRenderer struct{ b *moduleButton }

func (r *moduleButtonRenderer) Objects() []fyne.CanvasObject {
	return []fyne.CanvasObject{r.b.bg, r.b.text}
}
func (r *moduleButtonRenderer) Destroy() {}
func (r *moduleButtonRenderer) Layout(size fyne.Size) {
	r.b.bg.Resize(size)
	textMin := r.b.text.MinSize()
	r.b.text.Resize(textMin)
	r.b.text.Move(fyne.NewPos(8, (size.Height-textMin.Height)/2))
}
func (r *moduleButtonRenderer) MinSize() fyne.Size {
	m := r.b.text.MinSize()
	return fyne.NewSize(m.Width+16, m.Height+10)
}
func (r *moduleButtonRenderer) Refresh() {
	r.b.updateTint()
	r.b.text.Refresh()
}

// makeThemeButton crea un botón de tema con icono dinámico (moon/sun/custom).
// Al tocarlo alterna solo entre dark y light; nunca entra a custom.
func makeThemeButton(tm *appTheme.ThemeManager) *widget.Button {
	var btn *widget.Button
	btn = widget.NewButtonWithIcon("", tm.IconResource(), func() {
		tm.Toggle()
		btn.SetIcon(tm.IconResource())
	})
	btn.Importance = widget.LowImportance
	return btn
}

// MakeLoginUI crea la pantalla de login
func MakeLoginUI(w fyne.Window, tm *appTheme.ThemeManager, toastMgr *toast.ToastManager, connChecker *connectivity.Checker, wifiSVG, wifiOffSVG, titlePNG, icodaPNG []byte, onLogin func(username, password string)) fyne.CanvasObject {
	usernameEntry := widget.NewEntry()
	usernameEntry.SetPlaceHolder("Usuario")

	passwordEntry := widget.NewPasswordEntry()
	passwordEntry.SetPlaceHolder("Contraseña")

	statusLabel := widget.NewLabel("")
	statusLabel.TextStyle = fyne.TextStyle{Italic: true}

	var loginButton *widget.Button
	loginButton = widget.NewButtonWithIcon("Iniciar sesión", theme.LoginIcon(), func() {
		username := usernameEntry.Text
		password := passwordEntry.Text

		if username == "" || password == "" {
			statusLabel.SetText("Usuario y contraseña requeridos")
			return
		}

		statusLabel.SetText("Conectando...")
		loginButton.Disable()

		go func() {
			onLogin(username, password)
			// El callback manejará el resultado y cambiará de pantalla
			fyne.Do(func() {
				loginButton.Enable()
			})
		}()
	})
	loginButton.Importance = widget.HighImportance

	usernameEntry.OnSubmitted = func(_ string) { passwordEntry.FocusGained() }
	passwordEntry.OnSubmitted = func(_ string) { loginButton.OnTapped() }

	titleImg := canvas.NewImageFromResource(fyne.NewStaticResource("title.png", titlePNG))
	titleImg.FillMode = canvas.ImageFillContain
	titleImg.SetMinSize(fyne.NewSize(198, 48))
	icodaImg := canvas.NewImageFromResource(fyne.NewStaticResource("icoda.png", icodaPNG))
	icodaImg.FillMode = canvas.ImageFillContain
	icodaImg.SetMinSize(fyne.NewSize(96, 96))

	headerStack := container.NewStack(icodaImg, titleImg)
	header := container.NewPadded(container.NewCenter(headerStack))

	// Indicador de conectividad en el header del login
	connIndicator := NewConnectivityIndicator(wifiSVG, wifiOffSVG)
	connChecker.OnStatusChange(func(s connectivity.Status) {
		fyne.Do(func() {
			connIndicator.UpdateStatus(s)
		})
	})
	connChecker.Start()
	// Forzar actualización inicial
	connIndicator.UpdateStatus(connChecker.Status())

	headerRight := container.NewHBox(connIndicator, makeThemeButton(tm))
	topBar := container.NewBorder(nil, nil, nil, headerRight, nil)

	form := container.NewVBox(
		widget.NewLabel(""),
		usernameEntry,
		passwordEntry,
		widget.NewLabel(""),
		loginButton,
		statusLabel,
	)

	centered := container.NewCenter(form)
	return container.NewBorder(
		topBar,
		nil, nil, nil,
		container.NewCenter(container.NewVBox(
			header,
			container.NewPadded(centered),
		)),
	)
}

// MakeMainUI crea la pantalla principal con 3 paneles (sin background; el bg se pinta a nivel de ventana).
// refreshBg reconstruye el background de la ventana con la paleta actual.
func MakeMainUI(w fyne.Window, username string, tm *appTheme.ThemeManager, pm *appTheme.PaletteManager, toastMgr *toast.ToastManager, connChecker *connectivity.Checker, client *api.Client, wifiSVG, wifiOffSVG, userSVG, titlePNG, icodaPNG []byte, refreshBg func(), onLogout func()) fyne.CanvasObject {

	// ---- Indicador de conectividad ----
	connIndicator := NewConnectivityIndicator(wifiSVG, wifiOffSVG)
	connChecker.OnStatusChange(func(s connectivity.Status) {
		fyne.Do(func() {
			connIndicator.UpdateStatus(s)
		})
	})
	connChecker.Start()
	connIndicator.UpdateStatus(connChecker.Status())

	// ---- Panel izquierdo ----
	// Header: title.png al frente, icoda.png detrás (la transparencia del wordmark lo deja ver).
	titleImg := canvas.NewImageFromResource(fyne.NewStaticResource("title.png", titlePNG))
	titleImg.FillMode = canvas.ImageFillContain
	titleImg.SetMinSize(fyne.NewSize(132, 32))
	icodaImg := canvas.NewImageFromResource(fyne.NewStaticResource("icoda.png", icodaPNG))
	icodaImg.FillMode = canvas.ImageFillContain
	icodaImg.SetMinSize(fyne.NewSize(96, 96))

	// Stack estira ambos al tamaño del header; ImageFillContain conserva proporción y centra.
	headerStack := container.NewStack(icodaImg, titleImg)
	// Separador theme-aware: blanco en tema oscuro, negro en claro (ForegroundColor).
	// Se actualiza solo al alternar el tema.
	sepLine := newFgSeparator()
	// Espacio decente alrededor del título + línea discreta que lo separa de los módulos.
	appHeader := container.NewVBox(
		container.NewPadded(container.NewCenter(headerStack)),
		sepLine,
	)

	// Lista de módulos
	type module struct {
		name string
	}
	modules := []module{
		{"Barberos"},
		{"Clientes"},
		{"Servicios"},
		{"Ventas"},
		{"Ajustes"},
	}

	// Título del módulo en el panel superior (se actualiza al seleccionar)
	moduleTitle := widget.NewLabelWithStyle("Barberos", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// Contenedor del contenido de la opción seleccionada: fondo gris
	// translúcido del tema y encima el contenido (vacío por ahora;
	// Ajustes muestra el selector de paleta).
	contentStack := container.NewStack()
	moduleContent := container.NewStack(newTranslucentRect(), contentStack)

	// Botones de módulo
	var moduleButtons []*moduleButton
	for _, m := range modules {
		m := m
		var btn *moduleButton
		btn = newModuleButton(m.name, pm, func() {
			for _, other := range moduleButtons {
				other.SetSelected(other == btn)
			}
			moduleTitle.SetText(m.name)
			contentStack.RemoveAll()
			if m.name == "Ajustes" {
				contentStack.Add(makeSettingsContent(pm, refreshBg, w.Canvas()))
			} else {
				contentStack.Add(makeModuleContent(m.name, client, pm, toastMgr, w))
			}
		})
		moduleButtons = append(moduleButtons, btn)
	}
	// La primera opción aparece seleccionada y su contenido cargado por defecto.
	if len(moduleButtons) > 0 {
		moduleButtons[0].onTap()
	}
	// Al cambiar la paleta, las opciones se re-tiñen (hover y seleccionada).
	pm.OnChange(func() {
		fyne.Do(func() {
			for _, b := range moduleButtons {
				b.Refresh()
			}
		})
	})

	modulesList := container.NewVBox()
	for _, btn := range moduleButtons {
		modulesList.Add(btn)
	}

	// Utilidades abajo del panel izquierdo
	themeBtn := makeThemeButton(tm)
	bottomUtilities := container.NewHBox(connIndicator, themeBtn)

	leftPanel := container.NewBorder(
		appHeader,       // top (title.png + icoda.png)
		bottomUtilities, // bottom
		nil, nil,
		modulesList, // center (módulos + espacio vacío abajo)
	)

	// ---- Panel superior ----
	searchEntry := widget.NewEntry()
	searchEntry.SetPlaceHolder("Buscar...")

	// Sección de usuario: icono + nombre + dropdown
	userIconRes := fyne.NewStaticResource("user.svg", colorizeSVG(userSVG, "#E0E0E0"))
	userIcon := canvas.NewImageFromResource(userIconRes)
	userIcon.SetMinSize(fyne.NewSize(24, 24))
	userIcon.FillMode = canvas.ImageFillContain

	userLabel := widget.NewLabel(username)

	var userMenuBtn *widget.Button
	userMenuBtn = widget.NewButton("▼", func() {
		menu := fyne.NewMenu("",
			fyne.NewMenuItem("Cerrar sesión", onLogout),
		)
		popup := widget.NewPopUpMenu(menu, w.Canvas())
		popup.ShowAtPosition(fyne.NewPos(w.Canvas().Size().Width-180, 40))
	})
	userMenuBtn.Importance = widget.LowImportance

	userSection := container.NewHBox(userIcon, userLabel, userMenuBtn)

	topPanel := container.NewBorder(
		nil, nil,
		moduleTitle, // left
		userSection, // right
		searchEntry, // center
	)

	// ---- Layout principal ----
	// Fondos translúcidos (color del tema al 70%) detrás de los paneles.
	leftPanel = container.NewStack(newTranslucentRect(), leftPanel)
	topPanel = container.NewStack(newTranslucentRect(), topPanel)

	rightSide := container.NewBorder(topPanel, nil, nil, nil, moduleContent)
	appLayout := container.NewBorder(nil, nil, leftPanel, nil, rightSide)

	mainContent := container.NewStack(
		appLayout,
		toastMgr.Overlay(),
	)

	return mainContent
}

// ColorizeBackground reemplaza los placeholders del SVG de background con los colores dados (hex).
func ColorizeBackground(svg []byte, wave1, wave2 string) []byte {
	s := string(svg)
	s = strings.ReplaceAll(s, "__WAVE_LINE_1__", wave1)
	s = strings.ReplaceAll(s, "__WAVE_LINE_2__", wave2)
	return []byte(s)
}

// BackgroundResourceName devuelve un nombre único por combinación de colores,
// para evitar el cache de texturas SVG de Fyne (que se indexa por nombre).
func BackgroundResourceName(wave1, wave2 string) string {
	return "bg-" + strings.TrimPrefix(wave1, "#") + "-" + strings.TrimPrefix(wave2, "#") + ".svg"
}

// makeSettingsContent construye el contenido del módulo Ajustes:
// solo filas con etiqueta + cuadrado; el picker grande aparece como popup centrado al tocar.
func makeSettingsContent(pm *appTheme.PaletteManager, refreshBg func(), canvas fyne.Canvas) fyne.CanvasObject {
	title := widget.NewLabelWithStyle("Tema / Paleta de colores", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})

	// Abre el picker grande centrado en el contenedor para editar un color.
	// onChange se dispara en cada selección y actualiza swatch + paleta + background.
	openPicker := func(currentHex string, onChange func(string)) {
		picker := NewColorPicker(currentHex, onChange)
		popup := widget.NewPopUp(container.NewPadded(picker), canvas)
		canvasSize := canvas.Size()
		popupSize := popup.MinSize()
		x := (canvasSize.Width - popupSize.Width) / 2
		y := (canvasSize.Height - popupSize.Height) / 2
		if x < 0 {
			x = 0
		}
		if y < 0 {
			y = 0
		}
		popup.ShowAtPosition(fyne.NewPos(float32(x), float32(y)))
	}

	// --- Wave line 1 ---
	swatch1 := NewSwatch(pm.Wave1(), nil)
	swatch1.onTap = func() {
		openPicker(pm.Wave1(), func(hex string) {
			pm.SetWave1(hex)
			swatch1.SetColor(hex)
			refreshBg()
		})
	}
	wave1Row := container.NewBorder(nil, nil, widget.NewLabel("Línea de onda 1"), swatch1, nil)

	// --- Wave line 2 ---
	swatch2 := NewSwatch(pm.Wave2(), nil)
	swatch2.onTap = func() {
		openPicker(pm.Wave2(), func(hex string) {
			pm.SetWave2(hex)
			swatch2.SetColor(hex)
			refreshBg()
		})
	}
	wave2Row := container.NewBorder(nil, nil, widget.NewLabel("Línea de onda 2"), swatch2, nil)

	content := container.NewVBox(
		title,
		widget.NewSeparator(),
		wave1Row,
		widget.NewLabel(""),
		wave2Row,
	)

	return container.NewPadded(content)
}

// colorizeSVG reemplaza el stroke #000000 por el color dado.
func colorizeSVG(svg []byte, hexColor string) []byte {
	return []byte(strings.ReplaceAll(string(svg), `stroke="#000000"`, `stroke="`+hexColor+`"`))
}
