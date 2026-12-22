package master

import (
	"errors"
	"regexp"

	dto "github.com/nathanchristiawan02/icon-commission-system-backend/internal/dto/master"
)

var dimensionPattern = regexp.MustCompile(`(?i)^\s*\d+([.,]\d+)?\s*(cm)?\s*[x×]\s*\d+([.,]\d+)?\s*(cm)?\s*$`)

// Harga ukuran custom dihitung dari luas ukuran yang ada, jadi ukuran yang
// berharga harus bisa dibaca panjang dan lebarnya.
func validateSize(req dto.MasterSizeRequest) error {
	if req.BasePrice > 0 && !dimensionPattern.MatchString(req.Size) {
		return errors.New("ukuran harus ditulis panjang x lebar, misalnya 15x20")
	}
	return nil
}
