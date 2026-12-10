package ui

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	appTheme "barbershop-desktop/theme"
	"barbershop-desktop/api"
	"barbershop-desktop/toast"
)

// borderRect dibuja un borde con el color de la línea de onda 1 al 60%
// de opacidad; se re-tiñe al cambiar la paleta.
type borderRect struct {
	widget.BaseWidget
	rect *canvas.Rectangle
	pm   *appTheme.PaletteManager
}

func newBorderRect(pm *appTheme.PaletteManager) *borderRect {
	s := &borderRect{pm: pm}
	s.rect = canvas.NewRectangle(color.Transparent)
	s.rect.StrokeColor = waveTint(pm.Wave1(), 0x99) // 0x99 ≈ 60%
	s.rect.StrokeWidth = 2
	s.ExtendBaseWidget(s)
	return s
}

func (s *borderRect) CreateRenderer() fyne.WidgetRenderer {
	return &borderRectRenderer{s: s}
}

type borderRectRenderer struct{ s *borderRect }

func (r *borderRectRenderer) Objects() []fyne.CanvasObject { return []fyne.CanvasObject{r.s.rect} }
func (r *borderRectRenderer) Destroy()                     {}
func (r *borderRectRenderer) Layout(size fyne.Size)        { r.s.rect.Resize(size) }
func (r *borderRectRenderer) MinSize() fyne.Size           { return fyne.Size{} }
func (r *borderRectRenderer) Refresh() {
	r.s.rect.StrokeColor = waveTint(r.s.pm.Wave1(), 0x99) // 0x99 ≈ 60%
	r.s.rect.Refresh()
}

// borderedBox envuelve un contenido con el borde de onda 1 y un padding interno.
// Registra el borde en borders para poder refrescarlo al cambiar la paleta.
func borderedBox(pm *appTheme.PaletteManager, content fyne.CanvasObject, borders *[]*borderRect) fyne.CanvasObject {
	br := newBorderRect(pm)
	*borders = append(*borders, br)
	return container.NewStack(br, container.NewPadded(content))
}

// moduleField describe un campo editable de un módulo.
type moduleField struct {
	Key     string // clave JSON en el servidor
	Label   string // texto visible
	Numeric bool   // true si se envía como número
}

type moduleConfig struct {
	Endpoint string
	Fields   []moduleField
}

var moduleConfigs = map[string]moduleConfig{
	"Barberos": {
		Endpoint: "barbers",
		Fields: []moduleField{
			{Key: "name", Label: "Nombre"},
			{Key: "last_name", Label: "Apellido"},
			{Key: "phone", Label: "Teléfono"},
		},
	},
	"Clientes": {
		Endpoint: "clients",
		Fields: []moduleField{
			{Key: "name", Label: "Nombre"},
			{Key: "last_name", Label: "Apellido"},
			{Key: "phone", Label: "Teléfono"},
		},
	},
	"Servicios": {
		Endpoint: "services",
		Fields: []moduleField{
			{Key: "name", Label: "Nombre"},
			{Key: "service_type", Label: "Tipo"},
		},
	},
	"Ventas": {
		Endpoint: "sales",
		Fields: []moduleField{
			{Key: "client_id", Label: "ID cliente", Numeric: true},
			{Key: "date", Label: "Fecha"},
		},
	},
}

// formatValue convierte un valor JSON al texto a mostrar en la tabla.
func formatValue(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case float64:
		if x == float64(int(x)) {
			return strconv.Itoa(int(x))
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return x
	default:
		return fmt.Sprint(x)
	}
}

func rowID(row map[string]any) int {
	f, _ := row["id"].(float64)
	return int(f)
}

// makeModuleContent crea el contenido de un módulo de datos:
//   - arriba a la izquierda: inputs CRUD (añadir / editar / borrar)
//   - abajo a la izquierda: contenedor vacío (a trabajar después)
//   - derecha (todo el alto): tabla con los datos del módulo desde el servidor
//
// Los tres contenedores llevan borde con el color de onda 1 al 60%.
func makeModuleContent(name string, client *api.Client, pm *appTheme.PaletteManager, toastMgr *toast.ToastManager, w fyne.Window) fyne.CanvasObject {
	cfg, ok := moduleConfigs[name]
	if !ok {
		return widget.NewLabel("")
	}

	var borders []*borderRect

	// --- Tabla de datos (fila 0 = encabezado) ---
	var rows []map[string]any
	selectedID := -1

	headers := []string{"ID"}
	for _, f := range cfg.Fields {
		headers = append(headers, f.Label)
	}

	table := widget.NewTable(
		func() (int, int) { return len(rows) + 1, len(headers) },
		func() fyne.CanvasObject {
			lbl := widget.NewLabel("")
			lbl.Alignment = fyne.TextAlignCenter
			return lbl
		},
		func(id widget.TableCellID, cell fyne.CanvasObject) {
			lbl := cell.(*widget.Label)
			lbl.TextStyle = fyne.TextStyle{Bold: id.Row == 0}
			if id.Row == 0 {
				lbl.SetText(headers[id.Col])
				return
			}
			row := rows[id.Row-1]
			if id.Col == 0 {
				lbl.SetText(formatValue(row["id"]))
			} else {
				lbl.SetText(formatValue(row[cfg.Fields[id.Col-1].Key]))
			}
		},
	)
	table.SetColumnWidth(0, 50)
	for i := 1; i < len(headers); i++ {
		table.SetColumnWidth(i, 170)
	}

	// --- Inputs CRUD ---
	entries := make(map[string]*widget.Entry, len(cfg.Fields))
	inputRows := []fyne.CanvasObject{}
	for _, f := range cfg.Fields {
		entry := widget.NewEntry()
		entry.SetPlaceHolder(f.Label)
		entries[f.Key] = entry
		inputRows = append(inputRows, container.NewBorder(nil, nil, widget.NewLabel(f.Label), nil, entry))
	}

	table.OnSelected = func(id widget.TableCellID) {
		if id.Row == 0 || id.Row-1 >= len(rows) {
			return
		}
		row := rows[id.Row-1]
		selectedID = rowID(row)
		for _, f := range cfg.Fields {
			entries[f.Key].SetText(formatValue(row[f.Key]))
		}
	}

	reload := func() {
		go func() {
			data, err := client.List(cfg.Endpoint)
			fyne.Do(func() {
				if err != nil {
					toastMgr.Show("Error al cargar datos: "+err.Error(), toast.ToastError, 3*time.Second)
					return
				}
				rows = data
				table.Refresh()
			})
		}()
	}

	clearEntries := func() {
		for _, e := range entries {
			e.SetText("")
		}
	}

	payload := func() (map[string]any, bool) {
		p := make(map[string]any, len(cfg.Fields))
		for _, f := range cfg.Fields {
			txt := strings.TrimSpace(entries[f.Key].Text)
			if txt == "" {
				toastMgr.Show("Completa todos los campos.", toast.ToastWarning, 3*time.Second)
				return nil, false
			}
			if f.Numeric {
				n, err := strconv.Atoi(txt)
				if err != nil {
					toastMgr.Show(f.Label+" debe ser un número.", toast.ToastWarning, 3*time.Second)
					return nil, false
				}
				p[f.Key] = n
			} else {
				p[f.Key] = txt
			}
		}
		return p, true
	}

	addBtn := widget.NewButton("Añadir", func() {
		p, ok := payload()
		if !ok {
			return
		}
		go func() {
			if err := client.Create(cfg.Endpoint, p); err != nil {
				fyne.Do(func() { toastMgr.Show("Error al añadir: "+err.Error(), toast.ToastError, 3*time.Second) })
				return
			}
			fyne.Do(func() {
				toastMgr.Show("Registro añadido.", toast.ToastSuccess, 2*time.Second)
				clearEntries()
				reload()
			})
		}()
	})

	editBtn := widget.NewButton("Editar", func() {
		if selectedID < 0 {
			toastMgr.Show("Selecciona una fila de la tabla primero.", toast.ToastWarning, 3*time.Second)
			return
		}
		p, ok := payload()
		if !ok {
			return
		}
		go func() {
			if err := client.Update(cfg.Endpoint, selectedID, p); err != nil {
				fyne.Do(func() { toastMgr.Show("Error al editar: "+err.Error(), toast.ToastError, 3*time.Second) })
				return
			}
			fyne.Do(func() {
				toastMgr.Show("Registro actualizado.", toast.ToastSuccess, 2*time.Second)
				reload()
			})
		}()
	})

	deleteBtn := widget.NewButton("Borrar", func() {
		if selectedID < 0 {
			toastMgr.Show("Selecciona una fila de la tabla primero.", toast.ToastWarning, 3*time.Second)
			return
		}
		id := selectedID
		dialog.NewConfirm("Borrar registro",
			"¿Seguro que quieres borrar el registro "+strconv.Itoa(id)+"?",
			func(ok bool) {
				if !ok {
					return
				}
				go func() {
					if err := client.Delete(cfg.Endpoint, id); err != nil {
						fyne.Do(func() { toastMgr.Show("Error al borrar: "+err.Error(), toast.ToastError, 3*time.Second) })
						return
					}
					fyne.Do(func() {
						toastMgr.Show("Registro borrado.", toast.ToastSuccess, 2*time.Second)
						selectedID = -1
						clearEntries()
						table.UnselectAll()
						reload()
					})
				}()
			},
			w,
		).Show()
	})

	crudContent := container.NewVBox(append(inputRows, container.NewHBox(addBtn, editBtn, deleteBtn))...)

	// --- Layout: izquierda (CRUD arriba, vacío abajo) + tabla a la derecha ---
	leftColumn := container.NewBorder(
		borderedBox(pm, crudContent, &borders), // arriba izquierda: CRUD
		nil,
		nil, nil,
		borderedBox(pm, container.NewVBox(), &borders), // abajo izquierda: vacío por ahora
	)
	rightBox := borderedBox(pm, table, &borders)

	// La tabla va al centro para que rellene todo el espacio sobrante a la
	// derecha de la columna CRUD (en el slot right quedaba con ancho mínimo).
	layout := container.NewBorder(nil, nil, leftColumn, nil, rightBox)

	// Al cambiar la paleta, los bordes se re-tiñen con el nuevo color 1.
	pm.OnChange(func() {
		fyne.Do(func() {
			for _, b := range borders {
				b.Refresh()
			}
		})
	})

	reload()
	return layout
}
