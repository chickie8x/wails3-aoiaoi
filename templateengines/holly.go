package templateengines

import (
	"aoi/model"
	"aoi/utils"
	"fmt"
	"slices"
	"strings"
	"time"
)

type HollyRenderer struct {
}

func (h *HollyRenderer) Render(template string, req model.GenerateRequestObject, boards [][]string) error {
	lines, err := utils.TemplateTxtToArray(template, ",")

	if err != nil {
		return err
	}

	outputPath, err := utils.GetDefaultOutputPath(req.Machine)
	if err != nil {
		return err
	}

	for _, board := range boards {
		content := []string{}
		timestamp := time.Now().Format("20060201150405")
		for _, sn := range board {
			tmp := slices.Clone(lines)
			tmp[0] = req.Model
			tmp[1] = req.Model
			tmp[2] = sn
			tmp[3] = req.Line
			tmp[8] = req.Lane
			tmp[10] = timestamp
			content = append(content, strings.Join(tmp, ","))
		}
		fileContent := strings.Join(content, "\n")
		writeErr := utils.WriteFile(outputPath, fileContent, fmt.Sprintf("%s.txt", board[0]))
		if writeErr != nil {
			return writeErr
		}
	}

	return nil
}
