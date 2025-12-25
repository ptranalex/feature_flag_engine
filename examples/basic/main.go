package main

import (
	"context"
	"log"
	"time"

	"feature_flag_engine/ffx"
)

func main() {
	ctx := context.Background()

	engine, err := ffx.NewEngine(ffx.Config{
		Path:     "examples/basic/flags.yaml",
		Watch:    true,
		Debounce: 75 * time.Millisecond,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer engine.Close()

	attrs := ffx.Attributes{
		"user_id":     "u_123",
		"country":     "VN",
		"environment": "prod",
	}

	log.Printf("new_checkout enabled: %v\n", engine.IsEnabled(ctx, "new_checkout", attrs))

	// Edit examples/basic/flags.yaml to see hot reload take effect.
	time.Sleep(5 * time.Second)
}


