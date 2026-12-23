package main

import (
	"net/url"
	"strings"
)

var Version = "0.5.0"

// Links FolderTrace opens when the person picks them. The app itself sends nothing.
const (
	MoreAppsURL  = "https://secondshift.software"
	FeedbackURL  = "https://secondshift.software/feedback/?app=foldertrace"
	StoreID      = "9NG4J9PKM2WC"
	ReviewURL    = "ms-windows-store://review/?ProductId=" + StoreID
	SupportEmail = "support@secondshift.software"
)

// FeedbackMailto opens a new email to support with the app and version in the subject.
// Nothing else goes in it: no folder names, no paths.
func FeedbackMailto() string {
	subject := tr("feedback.subject", Version)
	return "mailto:" + SupportEmail + "?subject=" + strings.ReplaceAll(url.QueryEscape(subject), "+", "%20")
}

func main() {
	runUI()
}
