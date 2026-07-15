package templateengines

import (
	"aoi/model"
	"aoi/utils"
	"fmt"
	"slices"
	"time"
)

type SPIKYRenderer struct {
}

func (s *SPIKYRenderer) Render(template string, req model.GenerateRequestObject, boards [][]string) error {
	messages := []string{}

	lines, err := utils.TemplateCsvToArray(template)

	if err != nil {
		messages = append(messages, err.Error())
		return fmt.Errorf("failed to parse template: %w", err)
	}

	outputPath, err := utils.GetDefaultOutputPath(req.Machine)
	if err != nil {
		return err
	}

	for _, board := range boards {
		result := make([][]string, len(lines))
		for i := range lines {
			result[i] = append([]string(nil), lines[i]...)
		}
		timestamp := time.Now()
		date := timestamp.Format("01022006")
		time := timestamp.Format("150405")
		result[2][0] = req.Model
		batchSN := utils.BatchSNFromSN(board[0])
		if batchSN == "" {
			batchSN = "N/A"
		}
		result[2][3] = batchSN
		result[2][4] = date
		result[2][5] = time
		result[2][6] = time
		if req.Lane == "Lane1" {
			result[2][17] = "1"
		} else {
			result[2][17] = "2"
		}

		if req.SideAB == "T" {
			result[2][18] = "Top"
		} else {
			result[2][18] = "Bottom"
		}

		for _, sn := range board {
			snRow := slices.Clone(result[5])
			snRow[0] = sn
			snRow[7] = date
			snRow[8] = time
			snRow[9] = time
			snRow[len(snRow)-1] = req.Model
			result = append(result, snRow)
		}
		result = append(result[:5], result[6:]...)
		writter := utils.WriteCsv(outputPath, result, fmt.Sprintf("%s.csv", board[0]))
		if writter != nil {
			return writter
		}
	}

	return nil
}
