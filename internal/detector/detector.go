package detector

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Krzysztofz01/video-lightning-detector/internal/analyzer"
	"github.com/Krzysztofz01/video-lightning-detector/internal/export"
	"github.com/Krzysztofz01/video-lightning-detector/internal/frame"
	"github.com/Krzysztofz01/video-lightning-detector/internal/options"
	"github.com/Krzysztofz01/video-lightning-detector/internal/printer"
	"github.com/Krzysztofz01/video-lightning-detector/internal/statistics"
)

// Detector instance that is able to perform a search after lightning strikes on a video file.
type Detector interface {
	Run(inputVideoPath, outputDirectoryPath string, ctx context.Context) error
}

type detector struct {
	options options.DetectorOptions
	printer printer.Printer
}

type DetectorResult struct {
	Detections           []int
	ProcessingTimeMillis int64
}

// Create a new video lightning detector instance with the specified options.
func CreateDetector(printer printer.Printer, options options.DetectorOptions) (Detector, error) {
	if printer == nil {
		return nil, errors.New("detector: invalid nil reference renderer provided")
	}

	if ok, msg := options.AreValid(); !ok {
		return nil, fmt.Errorf("detector: invalid options %s", msg)
	}

	printer.Debug("Detector create with options %+v", options)

	return &detector{
		options: options,
		printer: printer,
	}, nil
}

// Perform a lightning detection on the provided video specified by the file path and store the results at the specified directory path.
func (detector *detector) Run(inputVideoPath, outputDirectoryPath string, ctx context.Context) error {
	performanceMeasurements := export.PerformanceMeasurements{}
	processingTime := time.Now()
	detector.printer.Info("Starting the lightning hunt.")

	analyzer, err := analyzer.NewAnalyzer(inputVideoPath, outputDirectoryPath, detector.options, detector.printer)
	if err != nil {
		return fmt.Errorf("detector: failed to create the analyzer instance: %w", err)
	}

	analyzerResult, err := analyzer.GetFrames(ctx)
	if err != nil {
		return fmt.Errorf("detector: failed to access the frames via analysis stage: %w", err)
	}

	if analyzerResult.Precomputed {
		performanceMeasurements.AnalyzerPrecomputed = true
		performanceMeasurements.AnalyzerStageMillis = analyzerResult.PreanalyzedProcessingTimeMillis
	} else {
		performanceMeasurements.AnalyzerPrecomputed = false
		performanceMeasurements.AnalyzerStageMillis = analyzerResult.ProcessingTimeMillis
	}

	descriptiveStatistics := statistics.CreateDescriptiveStatistics(analyzerResult.Frames, int(detector.options.MovingMeanResolution))

	if detector.options.AutoThresholds {
		threshold := NewAutoThreshold(analyzerResult.Frames, descriptiveStatistics, detector.printer)

		if autoThresholdResult, err := threshold.ApplyToOptions(detector.options, AboveMeanOfDeviations); err != nil {
			return fmt.Errorf("detector: failed to perform the auto-threshold calculation: %w", err)
		} else {
			detector.options = autoThresholdResult.Options
			performanceMeasurements.AutoThresholdStageMillis = autoThresholdResult.ProcessingTimeMillis
		}
	}

	detectorResult, err := detector.PerformVideoDetection(analyzerResult.Frames, descriptiveStatistics)
	if err != nil {
		return fmt.Errorf("detector: video detection stage failed: %w", err)
	}

	performanceMeasurements.DetectorStageMillis = detectorResult.ProcessingTimeMillis

	exporter := export.NewExporter(inputVideoPath, outputDirectoryPath, detector.options, detector.printer)

	if err := exporter.Export(analyzerResult.Frames, descriptiveStatistics, performanceMeasurements, detectorResult.Detections); err != nil {
		return fmt.Errorf("detector: export stage failed: %w", err)
	}

	detector.printer.Info("Lightning hunting took: %s", time.Since(processingTime))
	return nil
}

// Helper function used to filter out indecies representing frames wihich meet the requirement thresholds.
func (detector *detector) PerformVideoDetection(framesCollection frame.FrameCollection, ds statistics.DescriptiveStatistics) (DetectorResult, error) {
	processingTime := time.Now()
	detector.printer.Debug("Starting the video detection stage.")

	var (
		frames          []*frame.Frame          = framesCollection.GetAll()
		detectionBuffer DiscreteDetectionBuffer = NewDiscreteDetectionBuffer(detector.options, AboveMovingMeanAllWeights)
		statistics      statistics.DescriptiveStatisticsEntry
	)

	progressStep, progressFinalize := detector.printer.ProgressSteps("Video detection stage.", len(frames))
	defer progressFinalize()

	for frameIndex, frame := range frames {
		if err := ds.AtP(frameIndex, &statistics); err != nil {
			return DetectorResult{}, fmt.Errorf("detector: failed to access frame descriptive statistics: %w", err)
		}

		if err := detectionBuffer.Push(frame, statistics); err != nil {
			return DetectorResult{}, fmt.Errorf("detector: failed to push the frame the detection buffer: %w", err)
		}

		progressStep()
	}

	processingTimeSince := time.Since(processingTime)
	detector.printer.Debug("Video detection stage finished. Stage took: %s", processingTimeSince)
	return DetectorResult{
		Detections:           detectionBuffer.ResolveIndexes(),
		ProcessingTimeMillis: processingTimeSince.Milliseconds(),
	}, nil
}
