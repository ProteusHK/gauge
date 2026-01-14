/*----------------------------------------------------------------
 *  Copyright (c) ThoughtWorks, Inc.
 *  Licensed under the Apache License, Version 2.0
 *  See LICENSE in the project root for license information.
 *----------------------------------------------------------------*/

package logger

import (
	"io"
	"regexp"
	"strings"
)

const portPrefix = "Listening on port:"

type CustomWriter struct {
	file io.Writer
	port chan string
}

func (w CustomWriter) Write(p []byte) (n int, err error) {
	line := string(p)
	if strings.Contains(line, portPrefix) {
		text := strings.ReplaceAll(line, "\r\n", "\n")

		// SPIKE: UDS parser — accept unix:/path or numeric port emitted after the prefix
		if idx := strings.Index(text, portPrefix); idx >= 0 {
			v := strings.TrimSpace(text[idx+len(portPrefix):])
			if i := strings.IndexAny(v, " \t\r\n\"}"); i >= 0 { v = v[:i] }
			if v != "" {
				w.port <- v
				return len(p), nil
			}
		}

		re := regexp.MustCompile(portPrefix + "([0-9]+)")
		f := re.FindStringSubmatch(text)
		if len(f) > 0 {
			w.port <- f[1]
			return len(p), nil
		}
	}
	return w.file.Write(p)
}

func NewCustomWriter(portChan chan string, outFile io.Writer, id string, isErrorStream bool) CustomWriter {
	return CustomWriter{
		port: portChan,
		file: Writer{
			File:                outFile,
			LoggerID:            id,
			ShouldWriteToStdout: true,
			isErrorStream:       isErrorStream,
		},
	}
}
