package main

import "embed"

//go:embed Web
var WebFS embed.FS

//go:embed Template
var TemplateFS embed.FS

//go:embed Module
var ModuleFS embed.FS
