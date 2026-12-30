package scanner

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"runtime"
	"sort"
	"sync"
)

type DuplicateGroup struct {
	Keep    *FileEntry // nil when group is 0 bytes (all files marked for action)
	Targets []FileEntry
	Size    int64
}

func FindDuplicates(opts FilterOptions) ([]DuplicateGroup, []FileEntry, int64, error) {
	candidates, _, err := FindByFilter(opts)
	if err != nil {
		return nil, nil, 0, err
	}

	// Step 1: Group by exact byte size first (eliminates unique sizes without reading disk)
	bySize := make(map[int64][]FileEntry)
	for _, f := range candidates {
		bySize[f.Size] = append(bySize[f.Size], f)
	}

	var sizeGroups [][]FileEntry
	for _, grp := range bySize {
		if len(grp) >= 2 {
			sizeGroups = append(sizeGroups, grp)
		}
	}

	// Step 2: Parallel SHA-256 hashing across CPU cores
	type hashJob struct {
		file FileEntry
	}
	type hashResult struct {
		file FileEntry
		hash string
		err  error
	}

	jobs := make(chan hashJob, 100)
	results := make(chan hashResult, 100)

	numWorkers := runtime.NumCPU()
	var wg sync.WaitGroup
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobs {
				if job.file.Size == 0 {
					results <- hashResult{file: job.file, hash: "EMPTY_FILE"}
					continue
				}
				h, err := computeSHA256(job.file.Path)
				results <- hashResult{file: job.file, hash: h, err: err}
			}
		}()
	}

	go func() {
		for _, grp := range sizeGroups {
			for _, f := range grp {
				jobs <- hashJob{file: f}
			}
		}
		close(jobs)
		wg.Wait()
		close(results)
	}()

	byHash := make(map[string][]FileEntry)
	for res := range results {
		if res.err == nil {
			byHash[res.hash] = append(byHash[res.hash], res.file)
		}
	}

	// Step 3: Sort each duplicate group by ModTime ascending (newest at the end)
	var groups []DuplicateGroup
	var allTargets []FileEntry
	var totalBytes int64

	for hash, grp := range byHash {
		if len(grp) < 2 {
			continue
		}

		sort.Slice(grp, func(i, j int) bool {
			if grp[i].ModTime.Equal(grp[j].ModTime) {
				return grp[i].Path < grp[j].Path
			}
			return grp[i].ModTime.Before(grp[j].ModTime)
		})

		if hash == "EMPTY_FILE" {
			groups = append(groups, DuplicateGroup{
				Keep:    nil,
				Targets: grp,
				Size:    0,
			})
			allTargets = append(allTargets, grp...)
			continue
		}

		newest := grp[len(grp)-1]
		older := grp[:len(grp)-1]

		groups = append(groups, DuplicateGroup{
			Keep:    &newest,
			Targets: older,
			Size:    newest.Size,
		})

		allTargets = append(allTargets, older...)
		totalBytes += newest.Size * int64(len(older))
	}

	sort.Slice(groups, func(i, j int) bool {
		return groups[i].Targets[0].Path < groups[j].Targets[0].Path
	})

	return groups, allTargets, totalBytes, nil
}

func computeSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	hasher := sha256.New()
	if _, err := io.Copy(hasher, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}
