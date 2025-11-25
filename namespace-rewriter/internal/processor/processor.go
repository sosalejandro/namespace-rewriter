package processor

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"go.uber.org/zap"
)

var skipExtensions = map[string]struct{}{
	".dll": {},
	".exe": {},
	".bin": {},
	".dat": {},
}

type Processor struct {
	RootDir       string
	SearchString  string
	ReplaceString string
	Logger        *zap.Logger
}

func NewProcessor(rootDir, searchString, replaceString string, logger *zap.Logger) *Processor {
	return &Processor{
		RootDir:       rootDir,
		SearchString:  searchString,
		ReplaceString: replaceString,
		Logger:        logger,
	}
}

func (p *Processor) Process() error {
	var wg sync.WaitGroup
	fileChan := make(chan string, 10)

	// Start a worker pool to process files.
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for filePath := range fileChan {
				if err := p.processFile(filePath); err != nil {
					p.Logger.Error("Error processing file",
						zap.String("file", filePath),
						zap.Error(err))
				}
			}
		}()
	}

	// Perform a BFS directory traversal.
	queue := []string{p.RootDir}
	for len(queue) > 0 {
		currentDir := queue[0]
		queue = queue[1:]

		files, err := os.ReadDir(currentDir)
		if err != nil {
			p.Logger.Error("Error reading directory",
				zap.String("directory", currentDir),
				zap.Error(err))
			continue
		}

		for _, file := range files {
			fullPath := filepath.Join(currentDir, file.Name())
			if file.IsDir() {
				queue = append(queue, fullPath)
			} else {
				ext := strings.ToLower(filepath.Ext(fullPath))
				if _, skip := skipExtensions[ext]; skip {
					p.Logger.Info("Skipping binary file", zap.String("file", fullPath))
					continue
				}
				fileChan <- fullPath
			}
		}
	}

	close(fileChan)
	wg.Wait()
	return nil
}

func (p *Processor) processFile(filePath string) error {
	inputFile, err := os.Open(filePath)
	if err != nil {
		p.Logger.Error("Error opening file",
			zap.String("file", filePath),
			zap.Error(err))
		return err
	}
	defer inputFile.Close()

	// Increase the scanner buffer size to support longer lines.
	scanner := bufio.NewScanner(inputFile)
	buf := make([]byte, 64*1024)   // initial 64KB buffer
	scanner.Buffer(buf, 1024*1024) // allow up to 1MB tokens

	var buffer bytes.Buffer
	for scanner.Scan() {
		line := scanner.Text()
		modifiedLine := strings.ReplaceAll(line, p.SearchString, p.ReplaceString)
		buffer.WriteString(modifiedLine + "\n")
	}
	if err := scanner.Err(); err != nil {
		p.Logger.Error("Error scanning file",
			zap.String("file", filePath),
			zap.Error(err))
		return err
	}

	// Write modified content back to file.
	return os.WriteFile(filePath, buffer.Bytes(), 0644)
}
