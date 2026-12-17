package dialog

import (
	"fmt"
	"log"
	"regexp"

	"github.com/awesome-gocui/gocui"
)

var (
	layoutStep = 3
	curView    = -1

	// This is for matching multiple default values in parameters
	parameterMultipleValueRegex = `(\|_.*?_\|)`
)

type Gui interface {
	SetView(name string, x0, y0, x1, y1 int, overlaps byte) (*gocui.View, error)
	SetCurrentView(name string) (*gocui.View, error)
	SetKeybinding(viewname string, key interface{}, mod gocui.Modifier, handler func(*gocui.Gui, *gocui.View) error) error
}

// createView sets up a new view with the given parameters.
func createView(g Gui, name string, coords [4]int, editable bool) (*gocui.View, error) {
	if StringInSlice(name, views) {
		return nil, nil
	}

	v, err := g.SetView(name, coords[0], coords[1], coords[2], coords[3], 0)
	if err != nil && err != gocui.ErrUnknownView {
		return nil, err
	}

	v.Title = name
	v.Wrap = true
	v.Autoscroll = true
	v.Editable = editable

	views = append(views, name)

	return v, nil
}

func generateSingleParameterView(g *gocui.Gui, name string, defaultParam string, coords [4]int, editable bool, optional bool) error {
	view, err := createView(g, name, coords, editable)
	if err != nil {
		return err
	}
	if view == nil {
		return nil
	}

	if optional {
		view.Title = name + " (optional)"
	}

	clearFn := func(g *gocui.Gui, v *gocui.View) error {
		v.Clear()
		_ = v.SetCursor(0, 0)
		return nil
	}
	g.SetKeybinding(view.Name(), gocui.KeyCtrlK, gocui.ModNone, clearFn)
	g.SetKeybinding(view.Name(), gocui.KeyCtrlU, gocui.ModNone, clearFn)

	fmt.Fprint(view, defaultParam)
	return nil
}

func generateMultipleParameterView(g *gocui.Gui, name string, defaultParams []string, coords [4]int, editable bool, optional bool) error {
	view, err := createView(g, name, coords, editable)
	if err != nil {
		return err
	}
	if view == nil {
		return nil
	}

	currentOpt := 0
	maxOpt := len(defaultParams)

	if maxOpt > 0 {
		fmt.Fprint(view, defaultParams[currentOpt])
	}

	viewTitle := name
	if optional {
		viewTitle += " (optional)"
	}
	// Adjust view title to hint the user about the available
	// options if there are more than one
	if maxOpt > 1 {
		viewTitle += " (UP/DOWN => Select value)"
	}

	view.Title = viewTitle

	clearFn := func(g *gocui.Gui, v *gocui.View) error {
		v.Clear()
		_ = v.SetCursor(0, 0)
		return nil
	}
	g.SetKeybinding(view.Name(), gocui.KeyCtrlK, gocui.ModNone, clearFn)
	g.SetKeybinding(view.Name(), gocui.KeyCtrlU, gocui.ModNone, clearFn)

	g.SetKeybinding(view.Name(), gocui.KeyArrowDown, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
		if maxOpt == 0 {
			return nil
		}
		next := currentOpt + 1
		if next >= maxOpt {
			next = 0
		}
		v.Clear()
		_ = v.SetCursor(0, 0)
		fmt.Fprint(v, defaultParams[next])
		currentOpt = next
		return nil
	})

	g.SetKeybinding(view.Name(), gocui.KeyArrowUp, gocui.ModNone, func(g *gocui.Gui, v *gocui.View) error {
		if maxOpt == 0 {
			return nil
		}
		prev := currentOpt - 1
		if prev < 0 {
			prev = maxOpt - 1
		}
		v.Clear()
		_ = v.SetCursor(0, 0)
		fmt.Fprint(v, defaultParams[prev])
		currentOpt = prev
		return nil
	})

	return nil
}

// GenerateParamsLayout generates CUI to receive params (legacy signature).
func GenerateParamsLayout(params [][2]string, command string) {
	specs := ParseParams(command)
	if len(specs) == 0 && len(params) > 0 {
		for _, pair := range params {
			specs = append(specs, ParamSpec{Name: pair[0], DefaultValue: pair[1]})
		}
	}
	GenerateParamsLayoutWithSpecs(specs, command)
}

// GenerateParamsLayoutWithSpecs generates CUI to receive params with support for
// dynamic $(cmd) candidates, multi-value defaults, and optional parameters.
func GenerateParamsLayoutWithSpecs(specs []ParamSpec, command string) {
	views = nil
	FinalParams = nil
	CurrentCommand = command

	g, err := gocui.NewGui(gocui.OutputNormal, false)
	if err != nil {
		log.Panicln(err)
	}
	defer g.Close()

	g.Highlight = true
	g.Cursor = true
	g.SelFgColor = gocui.ColorGreen

	g.SetManagerFunc(layout)

	maxX, maxY := g.Size()
	leftX := (maxX / 2) - (maxX / 3)
	rightX := (maxX / 2) + (maxX / 3)

	generateSingleParameterView(g, "Command(TAB/Shift-TAB => Switch, Ctrl-U => Clear, ENTER => Confirm):",
		command, [4]int{leftX, maxY / 10, rightX, maxY/10 + 5}, false, false)
	idx := 0

	// Create a view for each param
	for _, spec := range specs {
		coords := [4]int{
			leftX,
			(maxY / 4) + (idx+1)*layoutStep,
			rightX,
			(maxY / 4) + 2 + (idx+1)*layoutStep,
		}

		var candidates []string
		if spec.DynamicCmd != "" {
			if resolved, err := ResolveDynamicCandidates(spec.DynamicCmd); err == nil && len(resolved) > 0 {
				candidates = resolved
			}
		} else if len(spec.MultiValues) > 0 {
			candidates = spec.MultiValues
		} else {
			r := regexp.MustCompile(parameterMultipleValueRegex)
			matches := r.FindAllStringSubmatch(spec.DefaultValue, -1)
			if len(matches) > 0 {
				for _, p := range matches {
					candidates = append(candidates, p[1][2:len(p[1])-2])
				}
			}
		}

		if len(candidates) > 0 {
			generateMultipleParameterView(g, spec.Name, candidates, coords, true, spec.Optional)
		} else {
			defaultVal := spec.DefaultValue
			if spec.DynamicCmd != "" {
				// Dynamic command returned no candidates; leave empty for manual entry.
				defaultVal = ""
			}
			generateSingleParameterView(g, spec.Name, defaultVal, coords, true, spec.Optional)
		}
		idx++
	}

	initKeybindings(g)

	curView = 0
	if idx > 0 {
		curView = 1
	}
	g.SetCurrentView(views[curView])

	if err := g.MainLoop(); err != nil && err != gocui.ErrQuit {
		log.Panicln(err)
	}
}

func nextView(g Gui) error {
	next := curView + 1
	if next > len(views)-1 {
		next = 0
	}

	if _, err := g.SetCurrentView(views[next]); err != nil {
		return err
	}

	curView = next
	return nil
}

func prevView(g Gui) error {
	prev := curView - 1
	if prev < 0 {
		prev = len(views) - 1
	}

	if _, err := g.SetCurrentView(views[prev]); err != nil {
		return err
	}

	curView = prev
	return nil
}

func initKeybindings(g Gui) error {
	if err := g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit); err != nil {
		return err
	}

	if err := g.SetKeybinding("", gocui.KeyEnter, gocui.ModNone, evaluateParams); err != nil {
		return err
	}
	if err := g.SetKeybinding("", gocui.KeyTab, gocui.ModNone,
		func(g *gocui.Gui, v *gocui.View) error {
			return nextView(g)
		}); err != nil {
		return err
	}
	if err := g.SetKeybinding("", gocui.KeyBacktab, gocui.ModNone,
		func(g *gocui.Gui, v *gocui.View) error {
			return prevView(g)
		}); err != nil {
		return err
	}
	return nil
}

func layout(g *gocui.Gui) error {
	return nil
}

func quit(_ *gocui.Gui, _ *gocui.View) error {
	return gocui.ErrQuit
}
