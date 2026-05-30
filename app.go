package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// Greet returns a greeting for the given name
func (a *App) Greet(name string) string {
	return fmt.Sprintf("Hello %s, It's show time!", name)
}

// GetSerialPorts returns a list of available serial ports
func (a *App) GetSerialPorts() []string {
	pfx := "ttyS"
	if runtime.GOOS == "darwin" {
		pfx = "cu."
	}
	fsinfo, err := os.ReadDir("/dev")
	if err != nil {
		return nil
	}

	var result []string
	for _, fsi := range fsinfo {
		name := fsi.Name()
		if strings.HasPrefix(name, pfx) {
			result = append(result, "/dev/"+name)
		}
	}
	return result
}
