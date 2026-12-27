package main

import "embed"

//go:embed public
var publicFS embed.FS

//go:embed README.md
var readmeMD []byte

//go:embed docs/*.md
var docsFS embed.FS

//go:embed LICENSE
var licenseBytes []byte
