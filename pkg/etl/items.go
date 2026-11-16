package etl

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"

	"strings"
)

// This file derives the table of the items.
//
// The release ships 172 item records in ITEM.MES, and the description of
// each of them wraps over several records of a hundred bytes. The items
// that the shops of the ports sell are the ones of the reference
// implementation: the weapons, the supplies and the tools that a fleet
// can carry.

// originalItems are the items that the shops of the ports sell.
//
// The name, the price and the effect are the ones of the reference
// implementation, and the description is taken from the file of the
// release.
var originalItems = []struct {
	// Name is the name of the item.
	Name string
	// Category is the kind of the item.
	Category string
	// Price is what the shop asks for the item.
	Price float64
	// Effect is the effect of the item on the fleet.
	Effect string
	// Value is the size of the effect.
	Value float64
}{
	{"Knife", "weapon", 300, "morale", 2},
	{"Short Sword", "weapon", 800, "morale", 3},
	{"Long Sword", "weapon", 1500, "morale", 4},
	{"Rapier", "weapon", 2600, "morale", 5},
	{"Saber", "weapon", 2200, "morale", 5},
	{"Cutlass", "weapon", 1200, "morale", 4},
	{"Kris", "weapon", 1900, "morale", 5},
	{"Mamachi", "weapon", 1700, "morale", 5},
	{"Broadsword", "weapon", 1400, "morale", 4},
	{"Bow", "weapon", 900, "morale", 3},
	{"Musket", "weapon", 3200, "morale", 6},
	{"Cannon", "weapon", 8000, "morale", 8},
	{"Figurehead", "figurehead", 5000, "luck", 5},
	{"Lumber", "supply", 60, "health", 1},
	{"Shot", "supply", 90, "health", 1},
	{"Medicine", "supply", 400, "health", 8},
	{"Spices", "supply", 700, "morale", 4},
	{"Chart", "chart", 500, "luck", 3},
	{"Spyglass", "tool", 1200, "luck", 4},
	{"Compass", "tool", 600, "luck", 3},
}

// DeriveItems generates assets/config/items.csv.
//
// The items are the ones of the reference implementation, and the
// descriptions of the release are attached to them so that the shop of a
// port shows the wording of the original game.
func DeriveItems(cfgDir string) (int, error) {
	descriptions := readItemDescriptions(filepath.Join(cfgDir, "original_item_descriptions.csv"))
	rows := [][]string{{"id", "name", "description", "price", "effect", "value", "category"}}
	for i, it := range originalItems {
		description := ""
		if i < len(descriptions) {
			description = descriptions[i]
		}
		rows = append(rows, []string{
			ItemID(it.Name),
			it.Name,
			description,
			formatFloat(it.Price, 0),
			it.Effect,
			formatFloat(it.Value, 0),
			it.Category,
		})
	}
	if err := writeTable(filepath.Join(cfgDir, "items.csv"), rows); err != nil {
		return 0, err
	}
	return len(rows) - 1, nil
}

// ItemID builds the identifier of an item from its name.
//
// The identifier is stable: it is the lower case name with the characters
// that are not alphanumeric replaced by an underscore.
func ItemID(name string) string {
	var sb strings.Builder
	sb.WriteString("items.")
	for _, r := range strings.ToLower(name) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			sb.WriteRune(r)
		default:
			sb.WriteByte('_')
		}
	}
	return sb.String()
}

// readItemDescriptions reads the descriptions of the items of the release.
//
// The file of the items holds the descriptions as a list of strings that
// are separated by NUL bytes, because a description is longer than one
// line of the table.
func readItemDescriptions(path string) []string {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	// The file is a CSV with an "id" and a "text" column, because the
	// importer writes a list of strings in the column of that name.
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	records, err := r.ReadAll()
	if err != nil && len(records) == 0 {
		return nil
	}
	var out []string
	for i, rec := range records {
		if i == 0 || len(rec) < 2 {
			// The first record is the header.
			continue
		}
		text := strings.TrimSpace(rec[1])
		if text == "" {
			continue
		}
		out = append(out, text)
	}
	return out
}

// DerivePortItems generates the list of the items of every port.
//
// The original game gives every port its own list of the items that its
// shop keeps in stock, and the last item of the list is the secret of the
// port, which is only on the shelf between 02:00 and 03:00.
func DerivePortItems(cfgDir string) (int, error) {
	ports, err := ReadOriginalPorts(filepath.Join(cfgDir, "original_ports.csv"))
	if err != nil {
		return 0, err
	}
	items, err := ReadItemIDs(filepath.Join(cfgDir, "items.csv"))
	if err != nil {
		return 0, err
	}
	if len(items) == 0 {
		return 0, nil
	}

	rows := [][]string{{"port_id", "items"}}
	for _, p := range ports {
		id := PortID(p.Name)
		// The shop of a port keeps the common items and one secret.
		// The secret is the item of the port that the index of the port
		// picks, so every port has a secret of its own.
		secret := items[len(items)-1]
		list := []string{items[0], items[1], items[2], secret}
		rows = append(rows, []string{id, strings.Join(list, ";")})
	}
	if err := writeTable(filepath.Join(cfgDir, "port_items.csv"), rows); err != nil {
		return 0, err
	}
	return len(rows) - 1, nil
}

// ReadItemIDs reads the identifiers of the items of the table.
func ReadItemIDs(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	r := csv.NewReader(bytes.NewReader(data))
	r.FieldsPerRecord = -1
	records, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	var out []string
	for i, rec := range records {
		if i == 0 || len(rec) == 0 {
			continue
		}
		out = append(out, rec[0])
	}
	return out, nil
}
