package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ngthhung-dev/bartender-lite-cook/internal/store"
	"github.com/ngthhung-dev/bartender-lite-cook/pkg/dataset"
	"github.com/ngthhung-dev/bartender-lite-cook/pkg/label"
)

// Automation order chosen by dragging in the Automations window
// (comma-separated ids). Automations missing from it follow, by name.
const connectorOrderKey = "connector_order"

func connectorID(c store.Connector) string { return c.ID }

// GetConnectors returns saved file/SQL automations in the saved order.
func (a *App) GetConnectors() ([]store.Connector, error) {
	if a.store == nil {
		return nil, fmt.Errorf("workspace store is unavailable")
	}
	list, err := a.store.ListConnectors()
	if err != nil {
		return nil, err
	}
	return orderByID(list, connectorID, a.idListSetting(connectorOrderKey)), nil
}

// SetConnectorOrder saves the order of the automation list (ids, first to
// last) and returns the list in that order.
func (a *App) SetConnectorOrder(ids []string) ([]store.Connector, error) {
	if a.store == nil {
		return nil, fmt.Errorf("workspace store is unavailable")
	}
	list, err := a.store.ListConnectors()
	if err != nil {
		return nil, err
	}
	known := map[string]bool{}
	for _, c := range list {
		known[c.ID] = true
	}
	clean := make([]string, 0, len(ids))
	for _, id := range ids {
		if known[id] {
			clean = append(clean, id)
		}
	}
	if err := a.store.SetSetting(connectorOrderKey, strings.Join(clean, ",")); err != nil {
		return nil, err
	}
	return a.GetConnectors()
}

// DeleteConnectors removes several automations at once.
func (a *App) DeleteConnectors(ids []string) error {
	if a.store == nil {
		return fmt.Errorf("workspace store is unavailable")
	}
	for _, id := range ids {
		if err := a.store.DeleteConnector(id); err != nil {
			return err
		}
	}
	return nil
}

// SaveConnector creates or updates an automation.
func (a *App) SaveConnector(c store.Connector) (*store.Connector, error) {
	if a.store == nil {
		return nil, fmt.Errorf("workspace store is unavailable")
	}
	if strings.TrimSpace(c.Name) == "" {
		return nil, fmt.Errorf("connector name is required")
	}
	if c.ID == "" {
		c.ID = fmt.Sprintf("conn_%d", time.Now().UnixNano())
	}
	c.Path = cleanFolderPath(c.Path)
	if c.Kind != "file" && c.Kind != "sql" {
		return nil, fmt.Errorf("kind must be file or sql")
	}
	if c.IntervalSeconds < 5 {
		c.IntervalSeconds = 30
	}
	if c.PrinterID == "" {
		c.PrinterID = "zebra-zpl-203"
	}
	if c.Template == "" {
		if current := a.CurrentTemplate(); current != nil {
			c.Template = current.Name
		}
	}
	if err := a.store.SaveConnector(c); err != nil {
		return nil, err
	}
	return a.store.GetConnector(c.ID)
}

// DeleteConnector removes an automation.
func (a *App) DeleteConnector(id string) error {
	if a.store == nil {
		return fmt.Errorf("workspace store is unavailable")
	}
	return a.store.DeleteConnector(id)
}

// RunConnectorNow runs one automation immediately.
func (a *App) RunConnectorNow(id string) (string, error) {
	if a.store == nil {
		return "", fmt.Errorf("workspace store is unavailable")
	}
	c, err := a.store.GetConnector(id)
	if err != nil {
		return "", err
	}
	return a.runConnector(*c)
}

func (a *App) connectorLoop() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-a.connectorStop:
			return
		case <-ticker.C:
			a.tickConnectors()
		}
	}
}

func (a *App) tickConnectors() {
	if a.store == nil {
		return
	}
	list, err := a.store.ListConnectors()
	if err != nil {
		return
	}
	now := time.Now()
	for _, c := range list {
		if !c.Enabled {
			continue
		}
		if c.LastRun != "" {
			if last, err := time.Parse(time.RFC3339, c.LastRun); err == nil {
				if now.Sub(last) < time.Duration(c.IntervalSeconds)*time.Second {
					continue
				}
			}
		}
		a.connectorMu.Lock()
		if a.connectorRunning[c.ID] {
			a.connectorMu.Unlock()
			continue
		}
		a.connectorRunning[c.ID] = true
		a.connectorMu.Unlock()
		go func(c store.Connector) {
			defer func() {
				a.connectorMu.Lock()
				delete(a.connectorRunning, c.ID)
				a.connectorMu.Unlock()
			}()
			_, _ = a.runConnector(c)
		}(c)
	}
}

func (a *App) runConnector(c store.Connector) (string, error) {
	started := time.Now().UTC()
	status := ""
	var err error
	switch c.Kind {
	case "file":
		status, err = a.runFileConnector(&c)
	case "sql":
		status, err = a.runSQLConnector(&c)
	default:
		err = fmt.Errorf("unknown connector kind %q", c.Kind)
	}
	if err != nil {
		status = "error: " + err.Error()
	}
	// Idle ticks still update lastRun, but keep the last meaningful result so
	// the UI does not flip to "no new files" right after a successful print.
	recorded := status
	if status == "no new files" || status == "no new rows" {
		if c.LastStatus != "" {
			recorded = c.LastStatus
		}
	}
	if a.store != nil {
		_ = a.store.UpdateConnectorState(c.ID, started.Format(time.RFC3339), recorded, c.Seen)
	}
	return status, err
}

func (a *App) templateFor(c *store.Connector) (*label.Template, error) {
	if strings.TrimSpace(c.Template) == "" {
		return a.CurrentTemplate(), nil
	}
	return a.FindTemplate(c.Template)
}

// cleanFolderPath tidies a pasted folder path: Windows "Copy as path" wraps
// it in quotes, and stray spaces or a trailing slash are common.
func cleanFolderPath(p string) string {
	p = strings.TrimSpace(p)
	if len(p) >= 2 && (p[0] == '"' && p[len(p)-1] == '"' || p[0] == '\'' && p[len(p)-1] == '\'') {
		p = strings.TrimSpace(p[1 : len(p)-1])
	}
	if p == "" {
		return ""
	}
	return filepath.Clean(p)
}

// skipDropFile reports files a watch folder must ignore: Office lock files
// (~$Book.xlsx, made while the workbook is open) and hidden/temp files.
func skipDropFile(name string) bool {
	return strings.HasPrefix(name, "~$") || strings.HasPrefix(name, ".")
}

func (a *App) runFileConnector(c *store.Connector) (string, error) {
	folder := cleanFolderPath(c.Path)
	if folder == "" {
		return "", fmt.Errorf("folder path is required")
	}
	info, err := os.Stat(folder)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("folder not found: %s", folder)
	}
	seen := loadSeen(c.Seen)
	entries, err := os.ReadDir(folder)
	if err != nil {
		return "", err
	}
	processed := 0
	files := 0
	for _, entry := range entries {
		if entry.IsDir() || skipDropFile(entry.Name()) {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".csv" && ext != ".tsv" && ext != ".json" && ext != ".xlsx" && ext != ".xlsm" {
			continue
		}
		path := filepath.Join(folder, entry.Name())
		fingerprint, err := fileFingerprint(path)
		if err != nil || seen[fingerprint] {
			continue
		}
		files++
		table, err := dataset.LoadFile(path)
		if err != nil {
			seen[fingerprint] = true
			_ = moveTo(path, filepath.Join(folder, "error"))
			continue
		}
		tpl, err := a.templateFor(c)
		if err != nil {
			return "", err
		}
		if len(table.Rows) > 0 {
			if _, err := a.PrintBatch(tpl, c.PrinterID, c.Address, 1, table.Rows); err != nil {
				return "", err
			}
			processed += len(table.Rows)
		}
		seen[fingerprint] = true
		_ = moveTo(path, filepath.Join(folder, "processed"))
	}
	c.Seen = writeSeen(seen)
	if files == 0 {
		return "no new files", nil
	}
	return fmt.Sprintf("files=%d records=%d", files, processed), nil
}

func (a *App) runSQLConnector(c *store.Connector) (string, error) {
	if c.SourceID == "" {
		return "", fmt.Errorf("saved SQL connection is required")
	}
	table, err := a.QuerySavedSQLServer(c.SourceID, c.Query)
	if err != nil {
		return "", err
	}
	seen := loadSeen(c.Seen)
	newRows := make([]map[string]any, 0)
	for _, row := range table.Rows {
		hash, err := rowHash(row)
		if err != nil {
			continue
		}
		if seen[hash] {
			continue
		}
		seen[hash] = true
		newRows = append(newRows, row)
	}
	if len(newRows) == 0 {
		c.Seen = writeSeen(seen)
		return "no new rows", nil
	}
	tpl, err := a.templateFor(c)
	if err != nil {
		return "", err
	}
	if _, err := a.PrintBatch(tpl, c.PrinterID, c.Address, 1, newRows); err != nil {
		return "", err
	}
	c.Seen = writeSeen(seen)
	return fmt.Sprintf("rows=%d", len(newRows)), nil
}

func fileFingerprint(path string) (string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	raw := fmt.Sprintf("%s|%d|%d", path, info.Size(), info.ModTime().UnixNano())
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:]), nil
}

func rowHash(row map[string]any) (string, error) {
	data, err := json.Marshal(row)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

func loadSeen(raw string) map[string]bool {
	out := map[string]bool{}
	if raw != "" {
		_ = json.Unmarshal([]byte(raw), &out)
	}
	return out
}

func writeSeen(seen map[string]bool) string {
	if len(seen) > 2000 {
		trimmed := map[string]bool{}
		count := 0
		for k := range seen {
			if count >= 2000 {
				break
			}
			trimmed[k] = true
			count++
		}
		seen = trimmed
	}
	data, _ := json.Marshal(seen)
	return string(data)
}

func moveTo(path, dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	target := filepath.Join(dir, filepath.Base(path))
	if _, err := os.Stat(target); err == nil {
		ext := filepath.Ext(target)
		base := strings.TrimSuffix(filepath.Base(target), ext)
		target = filepath.Join(dir, fmt.Sprintf("%s-%d%s", base, time.Now().UnixNano(), ext))
	}
	return os.Rename(path, target)
}
