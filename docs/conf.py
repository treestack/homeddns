project = "HomeDDNS"
copyright = "HomeDDNS contributors"

extensions = ["myst_parser"]
myst_heading_anchors = 3  # anchors for links like providers.md#aws-route53

html_theme = "furo"
html_title = "HomeDDNS"
html_theme_options = {
    "source_repository": "https://github.com/treestack/homeddns/",
    "source_branch": "main",
    "source_directory": "docs/",
}

exclude_patterns = ["_build"]
