package actionModel

import (
	"github.com/project-eria/go-wot/dataSchema"
	"github.com/project-eria/go-wot/interaction"
)

// ponytail: object without declared properties, the object schema has none yet;
// the producer checks `stream` itself
var snapshotInput, _ = dataSchema.NewObject()

// A JPEG image: raw over HTTP, base64 in JSON
var snapshotOutput, _ = dataSchema.NewString(
	dataSchema.StringContentMediaType("image/jpeg"),
	dataSchema.StringContentEncoding("base64"),
)

var Snapshot = Meta{
	Title:       "Snapshot",
	Description: `Image taken now (JPEG). Input: {stream: "main"|"sub"}`,
	Options: []interaction.ActionOption{
		interaction.ActionInput(&snapshotInput),
		interaction.ActionOutput(&snapshotOutput),
	},
}
