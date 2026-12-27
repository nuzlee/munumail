package main

import "embed"

//go:embed public
var publicFS embed.FS

//go:embed README.md
var readmeMD []byte
