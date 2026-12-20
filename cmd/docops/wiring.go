package main

import (
	"os"

	"github.com/olle/docops/internal/app"
	"github.com/olle/docops/internal/engine"
	"github.com/olle/docops/internal/ui/pdf"
	"github.com/olle/docops/internal/ui/text"
	"github.com/olle/docops/internal/ui/tui"
)

func commandFor(cfg config) (command, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, err
	}

	eng := engine.New()
	source := app.NewSourceWithEngine(root, eng)

	switch {
	case cfg.debug > 0:
		return debugCommand{
			source: source,
			out:    os.Stdout,
			depth:  cfg.debug,
		}, nil
	case cfg.web:
		return serveCommand{
			addr:      cfg.addr,
			info:      source,
			presenter: text.HTML{},
			server:    stdHTTPServer{},
		}, nil
	case cfg.tui:
		return tuiCommand{
			screen: tui.New(source, tui.Options{In: os.Stdin, Out: os.Stdout}),
		}, nil
	case cfg.pdf:
		return staticCommand{
			info:      source,
			presenter: pdf.Presenter{},
			out:       os.Stdout,
		}, nil
	case cfg.html || cfg.markdown:
		return staticCommand{
			info:      source,
			presenter: staticPresenter(cfg.markdown),
			out:       os.Stdout,
		}, nil
	case cfg.txt:
		return staticCommand{
			info:      source,
			presenter: text.PlainText{},
			out:       os.Stdout,
		}, nil
	default:
		return greetCommand{
			info:      app.NewFixedSource(defaultName, nil),
			presenter: text.PlainText{},
			out:       os.Stdout,
		}, nil
	}
}

func staticPresenter(markdown bool) app.Presenter {
	if markdown {
		return text.Markdown{}
	}
	return text.HTML{}
}
