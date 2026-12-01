package importer

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
)

// Options configures an import run.
type Options struct {
	// RawDir is the directory that holds the original asset files.
	//
	// The directory is supplied by the user; nothing of it is ever
	// committed to the repository.
	RawDir string
	// SpecDir is the directory that holds the format specifications.
	SpecDir string
	// OutDir is the directory the converted tables are written to.
	OutDir string
	// SpritesDir is the directory the pictures are written to.
	//
	// When it is empty the pictures go into a folder named sprites that
	// stands next to OutDir.
	SpritesDir string
	// LogPath is the file the detailed audit log is written to.
	LogPath string
	// Verbose enables the per-record logging.
	Verbose bool
}

// Result summarises an import run.
type Result struct {
	// Tables holds the number of converted records per table.
	Tables map[string]int
	// Files holds the paths of the written files.
	Files []string
	// Problems holds the human readable notes about the conversion.
	Problems []string
}

// Report returns a human readable summary of the run.
func (r *Result) Report() string {
	out := "import finished:\n"
	names := make([]string, 0, len(r.Tables))
	for name := range r.Tables {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		out += fmt.Sprintf("  %-24s %d records\n", name, r.Tables[name])
	}
	for _, p := range r.Problems {
		out += "  problem: " + p + "\n"
	}
	return out
}

// Run executes the import of every specification of the spec directory.
//
// The function is the entry point of the "import" subcommand.
func Run(opts Options, log Logger) (*Result, error) {
	result := &Result{Tables: make(map[string]int)}

	if opts.RawDir == "" {
		return nil, fmt.Errorf("no raw directory given (--raw=...)")
	}
	if _, err := os.Stat(opts.RawDir); err != nil {
		return nil, fmt.Errorf("raw directory %s: %w", opts.RawDir, err)
	}
	if opts.OutDir == "" {
		opts.OutDir = filepath.Join("assets", "config")
	}
	if err := os.MkdirAll(opts.OutDir, 0o755); err != nil {
		return nil, fmt.Errorf("create output directory: %w", err)
	}

	specs, err := LoadSpecs(opts.SpecDir)
	if err != nil {
		return nil, err
	}
	if len(specs) == 0 {
		return nil, fmt.Errorf("no specification found in %s", opts.SpecDir)
	}

	for _, spec := range specs {
		log.Info("=== importing %s: %s", spec.Name, spec.Description)
		if err := importSpec(spec, opts, log, result); err != nil {
			// A failing specification does not abort the whole run: the
			// other tables are still converted, and the problems are
			// reported at the end.
			result.Problems = append(result.Problems, err.Error())
			log.Problem("%v", err)
		}
	}

	// --- the wind and the currents of the original game ---
	//
	// The wind is not a table of a specification: it is a file of its own
	// with a format of its own, and it is written into the tables of the
	// game rather than into the pictures of the towns.
	windFiles, windProblems := ExportWindTable(opts.RawDir, opts.OutDir, log)
	result.Files = append(result.Files, windFiles...)
	for _, p := range windProblems {
		result.Problems = append(result.Problems, p)
		log.Problem("%s", p)
	}

	// --- the world map of the original game ---
	//
	// The world map is a picture of its own, and it needs the executable
	// of the release for the eight base patterns of the decoder, which
	// live in its data segment and not in a file of the release.
	mapFiles, mapProblems := ExportWorldMapFile(opts.RawDir, spritesDir(opts), log)
	result.Files = append(result.Files, mapFiles...)
	for _, p := range mapProblems {
		result.Problems = append(result.Problems, p)
		log.Problem("%s", p)
	}

	// --- the story of the original game ---
	//
	// The story is the logic of the seven scenarios, and it is written
	// into the tables of the game so that the game can run it without
	// the files of the release.
	storyFiles, storyProblems := ExportStory(opts.RawDir, opts.OutDir, log)
	result.Files = append(result.Files, storyFiles...)
	for _, p := range storyProblems {
		result.Problems = append(result.Problems, p)
		log.Problem("%s", p)
	}

	// --- the coastline of the world map ---
	//
	// The land and sea mask of the game is the coastline of the release
	// and not a guess from the positions of the ports.
	terrainFiles, terrainProblems := ExportWorldMapTerrain(opts.RawDir, opts.OutDir, log)
	result.Files = append(result.Files, terrainFiles...)
	for _, p := range terrainProblems {
		result.Problems = append(result.Problems, p)
		log.Problem("%s", p)
	}
	return result, nil
}

// importSpec converts one specification.
func importSpec(spec *Spec, opts Options, log Logger, result *Result) error {
	// --- open the source ---
	reader, closer, err := openSource(spec, opts)
	if err != nil {
		return err
	}
	defer closer()

	for _, table := range spec.Tables {
		converted, err := ConvertTable(reader, spec, table, log)
		if err != nil {
			result.Problems = append(result.Problems, err.Error())
			log.Problem("%v", err)
			continue
		}
		for _, p := range converted.Problems {
			result.Problems = append(result.Problems, p)
			log.Problem("%s", p)
		}
		if err := writeTable(converted, opts.OutDir, log); err != nil {
			result.Problems = append(result.Problems, err.Error())
			log.Problem("%v", err)
			continue
		}
		result.Tables[table.Name] = len(converted.Rows)
		log.Info("table %s: %d records written", table.Name, len(converted.Rows))
	}

	// --- the sprite sheets ---
	for _, graphic := range spec.Graphics {
		if err := importGraphic(reader, graphic, opts, log, result); err != nil {
			result.Problems = append(result.Problems, err.Error())
			log.Problem("%v", err)
		}
	}

	// --- the pictures of the towns ---
	// The tiles of the ports and the maps of the towns need a reader of
	// their own, because the art of the towns is stored in segments and
	// the maps are grids of the indices of those tiles. Only the horizon
	// specification asks for them.
	if spec.Towns {
		files, problems := ExportTownData(opts.RawDir, spritesDir(opts), log)
		result.Files = append(result.Files, files...)
		for _, p := range problems {
			result.Problems = append(result.Problems, p)
			log.Problem("%s", p)
		}
	}
	return nil
}

// spritesDir returns the directory the pictures are written to.
//
// The pictures live next to the tables but in their own folder.
func spritesDir(opts Options) string {
	if opts.SpritesDir != "" {
		return opts.SpritesDir
	}
	return filepath.Join(opts.OutDir, "..", "sprites")
}

// importGraphic converts one sprite sheet and writes it as a PNG.
func importGraphic(r *Reader, spec GraphicSpec, opts Options, log Logger, result *Result) error {
	var (
		sheet *SpriteSheet
		err   error
	)
	if spec.LS11 {
		sheet, err = ReadSpriteSheetLS(r, spec, nil)
	} else {
		sheet, err = ReadSpriteSheet(r, spec, nil)
	}
	if err != nil {
		return err
	}
	dir := spritesDir(opts)
	files, err := WriteSpriteSheet(dir, sheet, nil)
	if err != nil {
		return err
	}
	for _, f := range files {
		result.Files = append(result.Files, f)
		log.Info("wrote %s", f)
	}
	log.Info("sprite sheet %s: %dx%d pixels, %dx%d tiles of %dx%d",
		spec.Name, sheet.Image.Bounds().Dx(), sheet.Image.Bounds().Dy(),
		sheet.TilesX, sheet.TilesY, sheet.TileWidth, sheet.TileHeight)
	return nil
}

// openSource opens the data source of a specification.
//
// It returns a reader over the data section and a closer that releases
// the underlying resources.
func openSource(spec *Spec, opts Options) (*Reader, func(), error) {
	// --- the file may be inside an archive ---
	if spec.Source.Archive != "" {
		archivePath := filepath.Join(opts.RawDir, spec.Source.Archive)
		archive, err := OpenArchive(archivePath)
		if err != nil {
			return nil, nil, err
		}
		entry, err := archive.Find(spec.Source.Path)
		if err != nil {
			archive.Close()
			return nil, nil, err
		}
		stream, size, err := archive.Open(entry)
		if err != nil {
			archive.Close()
			return nil, nil, err
		}
		length := spec.Source.Length
		if length <= 0 || length > size {
			length = size
		}
		reader := NewSectionReader(stream, spec.Source.Offset, length)
		return reader, func() {
			stream.Close()
			archive.Close()
		}, nil
	}

	// --- a plain file ---
	path := filepath.Join(opts.RawDir, spec.Source.Path)
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, fmt.Errorf("open %s: %w", path, err)
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	length := spec.Source.Length
	if length <= 0 || spec.Source.Offset+length > info.Size() {
		length = info.Size() - spec.Source.Offset
	}
	if length < 0 {
		f.Close()
		return nil, nil, fmt.Errorf("invalid data section in %s", path)
	}
	reader := NewReader(f, spec.Source.Offset, length)
	return reader, func() { f.Close() }, nil
}

// writeTable writes a converted table as a CSV and a JSON file.
//
// The two formats hold exactly the same data; the CSV is the canonical
// one for the runtime, the JSON is the convenient one for the tools.
func writeTable(t *Table, outDir string, log Logger) error {
	csvPath := filepath.Join(outDir, t.Name+".csv")
	f, err := os.Create(csvPath)
	if err != nil {
		return fmt.Errorf("create %s: %w", csvPath, err)
	}
	if err := WriteCSV(f, t); err != nil {
		f.Close()
		return fmt.Errorf("write %s: %w", csvPath, err)
	}
	if err := f.Close(); err != nil {
		return err
	}
	log.Info("wrote %s", csvPath)

	// --- the JSON variant ---
	jsonPath := filepath.Join(outDir, t.Name+".json")
	records := make([]map[string]string, 0, len(t.Rows))
	for _, row := range t.Rows {
		rec := make(map[string]string, len(t.Columns))
		for i, col := range t.Columns {
			if i < len(row.Cells) {
				rec[col] = row.Cells[i]
			}
		}
		records = append(records, rec)
	}
	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return fmt.Errorf("encode %s: %w", jsonPath, err)
	}
	if err := os.WriteFile(jsonPath, data, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", jsonPath, err)
	}
	log.Info("wrote %s", jsonPath)
	return nil
}

// copyStream copies a stream into a writer, returning the number of
// bytes that were copied.
func copyStream(dst io.Writer, src io.Reader) (int64, error) {
	return io.Copy(dst, src)
}
