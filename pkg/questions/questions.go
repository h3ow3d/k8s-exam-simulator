package questions

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// ValidationCheck represents a single kubectl-based check.
type ValidationCheck struct {
	Command  string `yaml:"command" json:"command"`
	Expected string `yaml:"expected" json:"expected"`
}

// Validation holds all checks for a question.
type Validation struct {
	Checks []ValidationCheck `yaml:"checks" json:"checks"`
}

// Question represents a single exam question loaded from a YAML file.
type Question struct {
	ID          string     `yaml:"id" json:"id"`
	Title       string     `yaml:"title" json:"title"`
	Description string     `yaml:"description" json:"description"`
	Validation  Validation `yaml:"validation" json:"validation"`
}

// LoadAll reads all question YAML files for the given track from questionsDir.
func LoadAll(questionsDir, track string) ([]Question, error) {
	dir := filepath.Join(questionsDir, track)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("could not read questions directory %q: %w", dir, err)
	}

	var qs []Question
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".yaml" {
			continue
		}
		q, err := loadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, fmt.Errorf("could not load question %q: %w", e.Name(), err)
		}
		qs = append(qs, q)
	}
	if len(qs) == 0 {
		return nil, fmt.Errorf("no questions found for track %q in %q", track, dir)
	}
	return qs, nil
}

func loadFile(path string) (Question, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Question{}, err
	}
	var q Question
	if err := yaml.Unmarshal(data, &q); err != nil {
		return Question{}, fmt.Errorf("invalid YAML: %w", err)
	}
	return q, nil
}

// Pick selects n random questions from qs (or all of them if n >= len(qs)).
func Pick(qs []Question, n int) []Question {
	if n >= len(qs) {
		return qs
	}
	shuffled := make([]Question, len(qs))
	copy(shuffled, qs)
	rand.Shuffle(len(shuffled), func(i, j int) {
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	})
	return shuffled[:n]
}
