package main

import (
	"fmt"
	"time"

	"github.com/0xPolygon/zkevm-bridge-service/config"
	"github.com/0xPolygon/zkevm-bridge-service/db"
	"github.com/0xPolygon/zkevm-bridge-service/log"
	cli "github.com/urfave/cli/v2"
)

func clearMigrationsCmd(ctx *cli.Context) error {
	configFilePath := ctx.String(flagCfg)
	network := ctx.String(flagNetwork)

	c, err := config.Load(configFilePath, network)
	if err != nil {
		return err
	}
	setupLog(c.Log)

	fmt.Println("Clearing migration records from gorp_migrations table...")
	err = db.ClearMigrationRecords(c.SyncDB)
	if err != nil {
		log.Error(err)
		return fmt.Errorf("failed to clear migration records: %w", err)
	}

	fmt.Println("✓ Successfully cleared migration records")
	fmt.Println("  Note: You may need to run migrations again with 'run' command")
	return nil
}

func resetDBCmd(ctx *cli.Context) error {
	configFilePath := ctx.String(flagCfg)
	network := ctx.String(flagNetwork)

	c, err := config.Load(configFilePath, network)
	if err != nil {
		return err
	}
	setupLog(c.Log)

	fmt.Println("WARNING: This will drop all schemas (sync, mt) and migration records!")
	fmt.Println("Press Ctrl+C to cancel, or wait 3 seconds to continue...")

	// Give user a moment to cancel
	time.Sleep(3 * time.Second)

	fmt.Println("Resetting database...")
	err = db.ResetDB(c.SyncDB)
	if err != nil {
		log.Error(err)
		return fmt.Errorf("failed to reset database: %w", err)
	}

	fmt.Println("✓ Successfully reset database")
	fmt.Println("  Note: You may need to run migrations again with 'run' command")
	return nil
}
