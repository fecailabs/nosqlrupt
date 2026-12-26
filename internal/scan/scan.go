package scan

import (
	"sort"
	"sync"
	"sync/atomic"

	"github.com/fecailabs/nosqlrupt/internal/detect"
	"github.com/fecailabs/nosqlrupt/internal/finding"
	"github.com/fecailabs/nosqlrupt/internal/httpx"
	"github.com/fecailabs/nosqlrupt/internal/inject"
)

type Options struct {
	Method      string
	Marker      string
	StopOnHigh  bool
	Concurrency int
}

func Run(client *httpx.Client, target, body, contentType string, variants []inject.Variant, options Options) []finding.Finding {
	if options.Concurrency < 1 {
		options.Concurrency = 1
	}
	baseline, err := client.Send(options.Method, target, body, contentType)
	if err != nil {
		return nil
	}
	baselineSignal := detect.FromResponse(baseline)

	var stop atomic.Bool
	var mutex sync.Mutex
	results := make(chan finding.Finding, len(variants))
	semaphore := make(chan struct{}, options.Concurrency)
	var group sync.WaitGroup

	for _, variant := range variants {
		if options.StopOnHigh && stop.Load() {
			break
		}
		group.Add(1)
		go func(variant inject.Variant) {
			defer group.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			if options.StopOnHigh && stop.Load() {
				return
			}
			variantTarget := target
			if variant.Target != "" {
				variantTarget = variant.Target
			}
			response, err := client.Send(options.Method, variantTarget, variant.Body, contentType)
			if err != nil {
				return
			}
			signal := detect.FromResponse(response)
			if detect.ContainsMarker(signal, options.Marker) && !detect.ContainsMarker(baselineSignal, options.Marker) {
				stop.Store(true)
				mutex.Lock()
				results <- finding.Finding{
					Kind:       "marker",
					Param:      variant.Param,
					Operator:   variant.Label,
					Payload:    variant.Payload,
					Confidence: "high",
					Evidence:   "marker " + options.Marker + " appeared in response",
				}
				mutex.Unlock()
				return
			}
			difference, changed := detect.Compare(baselineSignal, signal)
			if !changed {
				return
			}
			confidence := "medium"
			if difference.Kind == "access-improved" || difference.Kind == "redirect-change" {
				confidence = "high"
				stop.Store(true)
			}
			mutex.Lock()
			results <- finding.Finding{
				Kind:       difference.Kind,
				Param:      variant.Param,
				Operator:   variant.Label,
				Payload:    variant.Payload,
				Confidence: confidence,
				Evidence:   difference.Reason,
			}
			mutex.Unlock()
		}(variant)
	}
	group.Wait()
	close(results)

	var findings []finding.Finding
	for result := range results {
		findings = append(findings, result)
	}
	sortFindings(findings)
	return findings
}

func sortFindings(findings []finding.Finding) {
	rank := map[string]int{"high": 0, "medium": 1, "low": 2}
	sort.SliceStable(findings, func(a, b int) bool {
		if rank[findings[a].Confidence] != rank[findings[b].Confidence] {
			return rank[findings[a].Confidence] < rank[findings[b].Confidence]
		}
		if findings[a].Param != findings[b].Param {
			return findings[a].Param < findings[b].Param
		}
		return findings[a].Operator < findings[b].Operator
	})
}
