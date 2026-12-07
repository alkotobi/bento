package app

import "bento/internal/project"

func projectAssetInput(name, kind, mime string, data []byte) project.AssetInput {
	return project.AssetInput{Name: name, Kind: kind, MIME: mime, Data: data}
}
