package main

import (
	"fmt"
	"os"

	"charm.land/huh/v2"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go [demo1|demo2]")
		fmt.Println()
		fmt.Println("  demo1 - Dynamic OptionsFunc: top option disappears when scrolling")
		fmt.Println("  demo2 - Multi-line options: viewport doesn't show all options")
		os.Exit(1)
	}

	switch os.Args[1] {
	case "demo1":
		demo1DynamicOptionsHeight()
	case "demo2":
		demo2MultiLineViewport()
	default:
		fmt.Printf("Unknown demo: %s\n", os.Args[1])
		os.Exit(1)
	}
}

// demo1DynamicOptionsHeight reproduces an issue where a form with two Select
// fields in the same group — the second using OptionsFunc bound to the first —
// causes the top option to disappear when scrolling down.
//
// Steps to reproduce:
//  1. Run: go run main.go demo1
//  2. The form shows "Pick a category" and "Pick an item" on the same screen
//  3. Press Enter to confirm the default category ("Fruits")
//  4. Focus moves to the second select with 5 fruit options
//  5. Press Down arrow repeatedly to scroll through the options
//  6. Observe: the first option ("Apple") disappears from the viewport
//
// Expected: all options remain visible while scrolling (viewport should not
// clip the top option).
func demo1DynamicOptionsHeight() {
	var category string
	var item string

	categorySelect := huh.NewSelect[string]().
		Title("Pick a category:").
		Options(
			huh.NewOption("Fruits", "fruits"),
			huh.NewOption("Vegetables", "vegetables"),
			huh.NewOption("Grains", "grains"),
		).
		Value(&category)

	itemSelect := huh.NewSelect[string]().
		Title("Pick an item:").
		OptionsFunc(func() []huh.Option[string] {
			switch category {
			case "vegetables":
				return []huh.Option[string]{
					huh.NewOption("Carrot", "carrot"),
					huh.NewOption("Broccoli", "broccoli"),
					huh.NewOption("Spinach", "spinach"),
					huh.NewOption("Pepper", "pepper"),
				}
			case "grains":
				return []huh.Option[string]{
					huh.NewOption("Rice", "rice"),
					huh.NewOption("Wheat", "wheat"),
				}
			default: // fruits
				return []huh.Option[string]{
					huh.NewOption("Apple", "apple"),
					huh.NewOption("Banana", "banana"),
					huh.NewOption("Cherry", "cherry"),
					huh.NewOption("Dragonfruit", "dragonfruit"),
					huh.NewOption("Elderberry", "elderberry"),
				}
			}
		}, &category).
		Value(&item)

	form := huh.NewForm(
		huh.NewGroup(categorySelect, itemSelect),
	)

	err := form.Run()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Selected: category=%s, item=%s\n", category, item)
}

// demo2MultiLineViewport reproduces an issue where Select options with
// multi-line text (e.g. a name, description, and URL on separate lines)
// cause the viewport to not display all options, even when there is enough
// terminal space.
//
// This mirrors how our CLI builds select forms: option keys include the name
// plus description/URL on separate lines (appended with \n), and Height is
// set to pageSize + 2 to limit visible items (matching a 24-row terminal).
//
// Steps to reproduce:
//  1. Run: go run main.go demo2
//  2. The form shows a list of sample apps, each with 3 lines of text
//  3. Observe: not all options are visible even though the terminal has room
//  4. Scroll through options and observe viewport clipping
//
// Expected: the viewport should account for multi-line option height and
// show as many complete options as the terminal allows.
func demo2MultiLineViewport() {
	var selected string

	type sample struct {
		name string
		desc string
		url  string
	}

	samples := []sample{
		{"bolt-js-starter-template", "A simple Slack app built with Bolt for JavaScript", "github.com/slack-samples/bolt-js-starter-template"},
		{"bolt-python-starter-template", "A simple Slack app built with Bolt for Python", "github.com/slack-samples/bolt-python-starter-template"},
		{"bolt-js-assistant-template", "An AI assistant Slack app built with Bolt for JavaScript", "github.com/slack-samples/bolt-js-assistant-template"},
		{"bolt-python-assistant-template", "An AI assistant Slack app built with Bolt for Python", "github.com/slack-samples/bolt-python-assistant-template"},
		{"deno-starter-template", "A simple Slack app built with the Deno Slack SDK", "github.com/slack-samples/deno-starter-template"},
		{"bolt-js-custom-function-template", "Custom workflow steps with Bolt for JavaScript", "github.com/slack-samples/bolt-js-custom-function-template"},
		{"bolt-python-custom-function-template", "Custom workflow steps with Bolt for Python", "github.com/slack-samples/bolt-python-custom-function-template"},
		{"deno-message-translator", "Translate messages into other languages using DeepL", "github.com/slack-samples/deno-message-translator"},
		{"bolt-js-request-time-off", "A time-off request workflow built with Bolt for JavaScript", "github.com/slack-samples/bolt-js-request-time-off"},
		{"bolt-python-request-time-off", "A time-off request workflow built with Bolt for Python", "github.com/slack-samples/bolt-python-request-time-off"},
		{"deno-hello-world", "A Hello World example using the Deno Slack SDK", "github.com/slack-samples/deno-hello-world"},
		{"bolt-js-getting-started", "Getting started guide companion app for Bolt JS", "github.com/slack-samples/bolt-js-getting-started"},
	}

	// Build options the same way our CLI does: the option key includes
	// the name + description + URL on separate lines, and the value is
	// just the plain name.
	var opts []huh.Option[string]
	for i, s := range samples {
		key := fmt.Sprintf("%d. %s\n  %s\n  %s", i+1, s.name, s.desc, s.url)
		opts = append(opts, huh.NewOption(key, s.name))
	}

	// PageSize of 4 matches what our CLI uses (supports 24-row terminals).
	// Height is set to pageSize + 2, which is what our buildSelectForm does.
	pageSize := 4
	field := huh.NewSelect[string]().
		Title("Select a sample app:").
		Options(opts...).
		Height(pageSize + 2).
		Value(&selected)

	form := huh.NewForm(
		huh.NewGroup(field),
	)

	err := form.Run()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Selected: %s\n", selected)
}
