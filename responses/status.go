// Package responses mentransposisi model database menjadi bentuk JSON API.
// Nama kolom database (judul, deskripsi) dan nilai status berbahasa Indonesia
// (diajukan, disetujui, ditolak) hanya dikenal di sini dan di models; client
// selalu melihat nama dan nilai berbahasa Inggris.
package responses

import "app/models"

// statusNames maps each stored status to its API name.
var statusNames = map[models.Status]string{
	models.StatusDraft:     "draft",
	models.StatusSubmitted: "submitted",
	models.StatusApproved:  "approved",
	models.StatusRejected:  "rejected",
}

// StatusName returns the API name of a stored status.
func StatusName(status models.Status) string {
	if name, ok := statusNames[status]; ok {
		return name
	}

	return string(status)
}

// StatusNames lists every status name the API accepts: the English names it
// returns, and the stored Indonesian values the specification uses.
func StatusNames() []string {
	names := make([]string, 0, len(statusNames)*2)
	for _, status := range models.Statuses {
		names = append(names, statusNames[status])
	}
	for _, status := range models.Statuses {
		if string(status) != statusNames[status] {
			names = append(names, string(status))
		}
	}

	return names
}

// ParseStatus reads an API status name (or a stored value) into a status.
func ParseStatus(name string) (models.Status, bool) {
	for status, apiName := range statusNames {
		if name == apiName || name == string(status) {
			return status, true
		}
	}

	return "", false
}
