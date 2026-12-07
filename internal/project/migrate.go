package project

import "bento/core/apperr"

// Migrate brings a document from its format version to CurrentFormatVersion.
// It mutates in memory only; callers persist on save.
func Migrate(doc *Document) error {
	if doc == nil {
		return apperr.Wrap(apperr.ErrInvalidRequest, "nil project document", nil)
	}
	doc.normalize()
	if doc.FormatVersion > CurrentFormatVersion {
		return apperr.Wrap(apperr.ErrUnsupportedFormat,
			"unsupported project format version", nil)
	}
	for doc.FormatVersion < CurrentFormatVersion {
		from := doc.FormatVersion
		switch from {
		case 0:
			doc.FormatVersion = 1
		default:
			return apperr.Wrap(apperr.ErrMigrationFailed,
				"no migration for project format version", nil)
		}
		if doc.FormatVersion == from {
			return apperr.Wrap(apperr.ErrMigrationFailed,
				"project migration made no progress", nil)
		}
	}
	return doc.validate()
}
