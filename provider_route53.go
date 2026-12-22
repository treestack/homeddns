//go:build !single_provider || aws_route53

package main

import _ "github.com/treestack/homeddns/internal/provider/route53" // registers aws_route53
