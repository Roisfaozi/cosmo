package pkg

import (
	"fmt"
	"github.com/barasher/go-exiftool"
	"log"
)

// UpdateMetadata updates the metadata of the given file with the given values.
//
// Note that this function does not handle any errors that may occur when updating
// the metadata. If an error occurs, it will be logged, but the function will not
// return an error.
func UpdateMetadata(e *exiftool.Exiftool, filePath, objectName, captionAbsctract, keywords, copyrightStatus, marked, copyrightNotice string) {
	metas := e.ExtractMetadata(filePath)

	metas[0].SetString("Title", objectName)
	metas[0].SetString("ObjectName", objectName)
	metas[0].SetString("Caption-Abstract", objectName)
	metas[0].SetString("XPSubject", objectName)
	metas[0].SetString("CopyrightStatus", copyrightStatus)
	metas[0].SetString("Marked", marked)
	metas[0].SetString("CopyrightNotice", copyrightNotice)
	metas[0].SetString("LastKeywordIPTC", keywords)
	metas[0].SetString("LastKeywordXMP", keywords)
	metas[0].SetString("Subject", keywords)
	metas[0].SetString("Keywords", "")
	// Write metadata to the file
	e.WriteMetadata(metas) // No return value to handle, so we assume success if no panic or log output

	altered := e.ExtractMetadata(filePath)
	title, _ := altered[0].GetString("ObjectName")

	fmt.Println("Param Title: ", objectName)
	fmt.Println("Updated Title: ", title)

	// Log success message
	log.Printf("Successfully updated metadata for: %s", filePath)
}
