<p align="center">
  <img src="https://raw.githubusercontent.com/Krzysztofz01/video-lightning-detector/development/resources/project-image-video-lightning-detector.png" width="400" alt="video-lightning-detector logo">
</p>

# video-lightning-detector (vld)

[![Go Reference](https://pkg.go.dev/badge/github.com/Krzysztofz01/video-lightning-detector.svg)](https://pkg.go.dev/github.com/Krzysztofz01/video-lightning-detector)
![GitHub](https://img.shields.io/github/license/Krzysztofz01/video-lightning-detector)
![GitHub release (latest by date including pre-releases)](https://img.shields.io/github/v/release/Krzysztofz01/video-lightning-detector?include_prereleases)
![GitHub code size in bytes](https://img.shields.io/github/languages/code-size/Krzysztofz01/video-lightning-detector)
[![Website](https://img.shields.io/website?url=https%3A%2F%2Fvideo-lightning-detector.krzysztofzon.pl%2F)](https://video-lightning-detector.krzysztofzon.pl/)

A command-line tool for detecting and exporting video/live-stream footage frames that capture lightning strikes.

> [!NOTE]
> The project is under active development. Ongoing work focuses on improving classification quality and reducing processing time.

## Table of contents

- [Overview](#overview)
- [Requirements](#requirements)
- [Installation](#installation)
- [Usage](#usage)
- [Examples](#examples)
- [Project website](#project-website)
- [Citation](#citation)

## Overview

The project automates the analysis of video footage in order to detect frames that capture lightning strikes. The workflow consists of three stages: analysis, detection and export. The user selects a video recording and configures the parameters of each stage, including whether the detection thresholds are determined automatically or set manually.

During the analysis stage, frames are evaluated in terms of:

- perceived brightness
- channel-based differences between neighbouring frames
- segmentation-based differences between neighbouring frames

The detection stage performs a binary classification based on the calculated weights and determines whether a given frame captures a lightning strike. Positively classified frames can be exported as image files, and various statistics can be exported in to JSON reports for further research.

The tool is intended for:

- photographers
- storm chasers
- data engineers and software developers
- meteorologists

who want to automate their photography work, label data automatically, and more.

A detailed description of how the program works and of the algorithms it uses will be included in my thesis, which will be published in the future.

## Requirements

To build **vld**:

- [git](https://git-scm.com/) – to download the source code
- [task](https://taskfile.dev/) – the main build tool
- [Go](https://go.dev/) 1.24+ – to compile the source code locally
- [Docker](https://www.docker.com/) or [Podman](https://podman.io/) – *(optional)* to build the container image

To run **vld**:

- [FFmpeg](https://ffmpeg.org/) – the main video decoding and frame extraction tool

## Installation

### Build from source (Linux and Windows)

```sh
git clone https://github.com/Krzysztofz01/video-lightning-detector
cd video-lightning-detector
task build
./bin/vld version
```

### Build a container image (Linux and Windows)

```sh
git clone https://github.com/Krzysztofz01/video-lightning-detector
cd video-lightning-detector
task build:image
docker run --rm vld:latest vld version
```

## Usage

```
$ vld --help

A video analysis tool that allows to detect and export frames that have captured lightning strikes.

Usage:
  vld [command]

Available Commands:
  check       Check if the environment is correctly configured.
  help        Help about any command
  stream      Perform the analysis and detection stages on continuous video stream.
  version     Print the version numbers.
  video       Perform the analysis, detection and export stage on single video.

Flags:
  -h, --help                 help for vld
  -l, --log-level loglevel   The verbosity of the log messages printed to the standard output. (default info)
```

### `video` command

```
$ vld video --help

Perform the analysis, detection and export stage on single video.

Usage:
  vld video [flags]

Flags:
  -a, --auto-thresholds                                        Automatic determination of thresholds after video analysis. The specified thresholds will overwrite those determined.
  -t, --binary-threshold-difference-threshold float            The threshold used to determine the difference between two neighbouring frames after the binary thresholding segmentation process. See the documentation for more information on detection threshold values.
  -b, --brightness-threshold float                             The threshold used to determine the brightness of the frame. See the documentation for more information on detection threshold values.
  -c, --color-difference-threshold float                       The threshold used to determine the difference between two neighbouring frames on the color basis. See the documentation for more information on detection threshold values.
      --confusion-matrix-actual-detections-expression string   Expression indicating the range of frames that should be used as actual classification. Example: 4,5,8-10,12,14
  -n, --denoise denoisealgorithm                               The use of de-noising in the form of low-pass filters. Impact on the quality of weighting determination. Values: [ stackblur16, stackblur32, none, stackblur8 ] (default none)
      --detection-bounds-expression string                     An expression indicating consecutively the coordinates of the upper left point, width and height of the cutout (bounding box) of the recording to be processed.  Example: 0:0:100:200
      --export-frames-prefix string                            Name prefix for exported image files. (default "frame")
  -r, --export-report                                          Export a full report in JSON format.
  -h, --help                                                   help for video
  -p, --import-preanalyzed                                     Use the cached data associated with the video analysis or save it in case the video has not already been analysed.
  -i, --input-video-path string                                Input video to perform the lightning detection.
  -m, --moving-mean-resolution int32                           Resolution of the moving mean used when determining the statistics of the analysed frames. Has a direct impact on the accuracy of detection. (default 50)
  -o, --output-directory-path string                           Output directory path for export artifacts such as frames and reports in selected formats. By default, the input video name is used to derive the output directory name.
      --scaling-algorithm scalealgorithm                       Sampling interpolation algorithm to be used when scaling the video during analysis. Values: [ lanczos, area, default, bilinear, bicubic, nearest ] (default default)
  -s, --scaling-factor float                                   Scaling factor for the frame size of the recording. Has a direct impact on the performance, quality and processing time of recordings. (default 0.5)
  -f, --skip-frames-export                                     Skipping the step in which positively classified frames are exported to image files.
      --strict-explicit-threshold                              Omit strict validation of detection threshold ranges. (default true)

Global Flags:
  -l, --log-level loglevel   The verbosity of the log messages printed to the standard output. (default info)
```

## Examples

Check whether vld and the other required binaries are configured correctly:

```sh
vld check
```

Run the detector with default values and automatic threshold calculation. This is the most automated approach; results are saved to a `video_vld` directory (name derived from the input file):

```sh
vld video -i ~/path/to/video.mp4 -a
```

Scale down the frames to speed up processing when detection takes too long:

```sh
vld video -i ~/path/to/video.mp4 -a -s 0.1
```

Cache the analysis results so the analysis runs only once, and you can experiment further with the detection and export stages:

```sh
vld video -i ~/path/to/video.mp4 -a -p
```

Apply noise reduction when recording noise or movement in the footage causes false positives:

```sh
vld video -i ~/path/to/video.mp4 -a -n
```

Skip frame export and export a JSON report instead:

```sh
vld video -i ~/path/to/video.mp4 -a -f -r
```

Use explicit threshold values:

```sh
vld video -i ~/path/to/video.mp4 -t 0.002 -c 0.052 -b 0.035
```

Use automatic thresholds with an explicitly forced brightness threshold:

```sh
vld video -i ~/path/to/video.mp4 -a -b 0.035
```

Use a custom moving mean resolution:

```sh
vld video -i ~/path/to/video.mp4 -a -m 60
```

## Project website

More information about the work carried out on the project, as well as its commercial and scientific usage, is available on the project website: [video-lightning-detector.krzysztofzon.pl](https://video-lightning-detector.krzysztofzon.pl/).

## Citation

If you use this tool for research, experiments or other scientific purposes, please consider citing it.

BibTeX:

```tex
@software{video-lightning-detector,
  author       = {Krzysztof Zoń},
  title        = {Video Lightning Detector},
  year         = {2023},
  url          = {https://github.com/Krzysztofz01/video-lightning-detector},
}
```

RIS:

```text
TY  - COMP
AU  - Zoń, Krzysztof
TI  - Video Lightning Detector
PY  - 2023
UR  - https://github.com/Krzysztofz01/video-lightning-detector
ER  -
```

Plain text:

```text
Krzysztof Zoń. Video Lightning Detector. 2023
Available at: https://github.com/Krzysztofz01/video-lightning-detector
```
