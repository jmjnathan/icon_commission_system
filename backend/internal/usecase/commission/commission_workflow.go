package commission

import (
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"

	entity "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/commission"
	product "github.com/nathanchristiawan02/icon-commission-system-backend/internal/entity/master/product"
)

const (
	stepTodo       = "todo"
	stepInProgress = "in_progress"
	stepDone       = "done"
)

const (
	stepPrepare      = "persiapan_media"
	stepRaisedBorder = "raised_border"
	stepLinen        = "linen"
	stepGoldLeaf     = "gold_leaf"
	stepRevision     = "revisi"
	stepHook         = "pengait"
	stepBackCover    = "sampul_belakang"
	stepShipped      = "dikirim"
)

const (
	backCoverFlannel = "flannel"
	backCoverMotif   = "motif"
)

// workSteps adalah urutan pengerjaan satu ikon. needed kosong berarti tahap itu
// selalu ada.
var workSteps = []struct {
	key    string
	needed func(item entity.CommissionItem) bool
}{
	{key: stepPrepare},
	{key: stepRaisedBorder, needed: func(i entity.CommissionItem) bool { return i.RaisedBorder }},
	{key: stepLinen},
	{key: "gesso"},
	{key: "sketsa"},
	{key: stepGoldLeaf, needed: func(i entity.CommissionItem) bool { return i.GoldLeaf }},
	{key: "warna_dasar"},
	{key: "warna_terang_1"},
	{key: "warna_terang_2"},
	{key: "warna_terang_3"},
	{key: "highlight"},
	{key: stepRevision},
	{key: "varnish"},
	{key: stepHook, needed: func(i entity.CommissionItem) bool { return i.Hook }},
	{key: stepBackCover, needed: func(i entity.CommissionItem) bool { return i.BackCover != "" }},
	{key: "pengemasan"},
	{key: stepShipped},
}

// Tahap foto dari sebelum ada papan kerja.
var legacyStages = []string{"pewarnaan", "finishing", "selesai"}

func isProgressStage(stage string) bool {
	if slices.Contains(legacyStages, stage) {
		return true
	}
	for _, step := range workSteps {
		if step.key == stage {
			return true
		}
	}
	return false
}

// stepsOf berisi tahap yang berlaku untuk sebuah ikon beserta posisinya.
func stepsOf(item entity.CommissionItem) []entity.CommissionItemStep {
	steps := []entity.CommissionItemStep{}
	for _, step := range workSteps {
		if step.needed != nil && !step.needed(item) {
			continue
		}
		current := entity.CommissionItemStep{CommissionItemID: item.ID, Step: step.key, Status: stepTodo}
		for _, saved := range item.Steps {
			if saved.Step == step.key {
				current = saved
			}
		}
		steps = append(steps, current)
	}
	return steps
}

func statusOfStep(item entity.CommissionItem, key string) string {
	for _, saved := range item.Steps {
		if saved.Step == key {
			return saved.Status
		}
	}
	return stepTodo
}

func hasStep(item entity.CommissionItem, key string) bool {
	return slices.ContainsFunc(stepsOf(item), func(s entity.CommissionItemStep) bool {
		return s.Step == key
	})
}

// isPainted berarti semua tahap selain pengiriman sudah selesai.
func isPainted(item entity.CommissionItem) bool {
	for _, step := range stepsOf(item) {
		if step.Step != stepShipped && step.Status != stepDone {
			return false
		}
	}
	return true
}

// orderStatusOf menentukan status pesanan dari papan kerja semua ikonnya.
func orderStatusOf(items []entity.CommissionItem) string {
	shipped := true
	for _, item := range items {
		if !isPainted(item) {
			return statusInProgress
		}
		shipped = shipped && statusOfStep(item, stepShipped) == stepDone
	}
	if shipped {
		return statusDelivered
	}
	return statusCompleted
}

var sizePattern = regexp.MustCompile(`(?i)^\s*(\d+(?:[.,]\d+)?)\s*(?:cm)?\s*[x×]\s*(\d+(?:[.,]\d+)?)\s*(?:cm)?\s*$`)

func dimensionsOf(item entity.CommissionItem) (float64, float64, error) {
	if item.SizeID == nil {
		return item.CustomLength, item.CustomWidth, nil
	}

	match := sizePattern.FindStringSubmatch(item.Size.Size)
	if match == nil {
		return 0, 0, errors.New("ukuran " + item.Size.Name + " harus ditulis panjang x lebar supaya pemakaian kain bisa dihitung")
	}

	length, _ := strconv.ParseFloat(strings.ReplaceAll(match[1], ",", "."), 64)
	width, _ := strconv.ParseFloat(strings.ReplaceAll(match[2], ",", "."), 64)
	return length, width, nil
}

// Linen dilebihkan 4 cm di panjang dan lebarnya untuk dikaitkan ke belakang.
const linenAllowance = 4

// stockRoles adalah barang yang otomatis keluar dari gudang begitu tahapnya
// mulai dikerjakan.
var stockRoles = map[string]string{
	stepLinen:     product.RoleLinen,
	stepHook:      product.RoleHook,
	stepBackCover: product.RoleFlannel,
}

func usesStock(item entity.CommissionItem, step string) bool {
	if step == stepBackCover && item.BackCover != backCoverFlannel {
		return false
	}
	return stockRoles[step] != "" && hasStep(item, step)
}

// stockNeeded menghitung pemakaian barang untuk satu ikon. Kain dihitung dalam
// meter dari gulungan selebar fabricWidth cm, sebanding dengan luas potongannya.
func stockNeeded(item entity.CommissionItem, step string, fabricWidth float64) (float64, error) {
	if step == stepHook {
		return 1, nil
	}

	length, width, err := dimensionsOf(item)
	if err != nil {
		return 0, err
	}
	if step == stepLinen {
		length += linenAllowance
		width += linenAllowance
	}
	return length * width / (fabricWidth * 100), nil
}
