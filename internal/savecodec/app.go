package savecodec

import "context"

// App is the offline save-codec façade used by the importer.
type App struct{ ctx context.Context }

func NewApp() *App { return &App{} }

const charaProcessName = "granblue_fantasy_relink.exe"

func findProcessByName(string) (uint32, error) { return 0, context.Canceled }
