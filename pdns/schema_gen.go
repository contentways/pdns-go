package pdns

import "github.com/contentways/pdns-go/pdns/schema"

//go:generate sh generate.sh

//goverter:converter
//goverter:output:file ./zz_schema_converter.go
//goverter:output:package github.com/contentways/pdns-go/pdns
//goverter:name schemaConverter
type converter interface {
	ViewFromSchema(s schema.View) View
	NetworkFromSchema(s schema.Network) Network
	MetadataFromSchema(s schema.Metadata) Metadata
	CryptoKeyFromSchema(s schema.Cryptokey) CryptoKey
	TSIGKeyFromSchema(s schema.TSIGKey) TSIGKey
	AutoprimaryFromSchema(s schema.Autoprimary) Autoprimary
	CacheFlushResultFromSchema(s schema.CacheFlushResult) CacheFlushResult
	SearchResultFromSchema(s schema.SearchResult) SearchResult
	ConfigSettingFromSchema(s schema.ConfigSetting) ConfigSetting
	ServerFromSchema(s schema.Server) Server
	ZoneFromSchema(s schema.Zone) Zone
	RRSetFromSchema(s schema.RRSet) RRSet
	RecordFromSchema(s schema.Record) Record
	CommentFromSchema(s schema.Comment) Comment
}
