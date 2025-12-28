package main

import (
	"os"
	"path/filepath"
)

const SQLScriptsDir = "sql"

func ApplySQLScripts() error {
	entries, err := os.ReadDir(SQLScriptsDir)
	if err != nil {
		SendTelegramMessage("BackendPostgresTrigger: " + "Error reading sql scripts directory")
		return err
	}
	for _, entry := range entries {
		fileName := entry.Name()
		if filepath.Ext(fileName) == ".sql" {
			fullPath := filepath.Join(SQLScriptsDir, fileName)
			content, err := os.ReadFile(fullPath)
			if err != nil {
				SendTelegramMessage("BackendPostgresTrigger: " + "Error reading sql script file")
				return err
			}
			_, err = Db.Exec(string(content))
			if err != nil {
				SendTelegramMessage("BackendPostgresTrigger: " + "Error executing sql script")
				return err
			}
		}
	}
	return nil
}
