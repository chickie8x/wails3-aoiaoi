package templateengines

import (
	"aoi/model"
	"aoi/utils"
	"fmt"
	"slices"
	"strings"
	"time"
)

type JutzeV1Renderer struct {
}

func (j *JutzeV1Renderer) Render(template string, req model.GenerateRequestObject, boards [][]string) error {
	lines, err := utils.TemplateTxtToArray(template, "\r\n")

	if err != nil {
		return err
	}

	outputPath, err := utils.GetDefaultOutputPath(req.Machine)
	if err != nil {
		return err
	}

	for _, board := range boards {
		content := []string{}
		timestamp := time.Now()
		datetime := timestamp.Format("20060102150405")
		date := timestamp.Format("20060102")
		time := timestamp.Format("150405")
		for _, sn := range board {
			tmp := slices.Clone(lines)
			tmp[0] = req.Model
			tmp[1] = sn
			tmp[3] = req.Lane
			tmp[5] = datetime
			tmp[6] = date
			tmp[7] = time
			tmp[9] = req.SideAB
			content = append(content, strings.Join(tmp, "\r\n"))
		}
		fileContent := strings.Join(content, "\r\n \r\n")
		writeErr := utils.WriteFile(outputPath, fileContent, fmt.Sprintf("%s.txt", board[0]))
		if writeErr != nil {
			return writeErr
		}
	}
	return nil
}
