package services

import (
	"aoi/model"
	"aoi/templateengines"
	"aoi/utils"
	"fmt"
	"strings"
)

type FileHandler struct{}

func (h *FileHandler) GenerateFileContent(data model.GenerateRequestObject) model.Response[string] {
	messages := []string{}
	// Validate input data
	if err := utils.ValidateGenerateRequest(data); err != nil {
		messages = append(messages, err.Error())
		return model.Response[string]{
			Success: false,
			Message: strings.Join(messages, "\n"),
			Data:    "",
		}
	}

	//generate boards from sns
	sns := strings.Split(data.SN, ",")
	boardsns := [][]string{}
	failedSNs := []string{}
	for _, sn := range sns {
		board, err := utils.SNToBoard(data.LotSize, data.PcsPerBoard, sn)
		if err != nil {
			fmt.Println(err)
			failedSNs = append(failedSNs, sn)
			continue
		}

		boardsns = append(boardsns, board)
	}

	if len(boardsns) == 0 {
		messages = append(messages, "No valid boards generated, check your SNs: ["+strings.Join(failedSNs, ", ")+"]")
		return model.Response[string]{
			Success: false,
			Message: strings.Join(messages, "\n"),
			Data:    "",
		}
	}

	// Get template file
	template, err := utils.GetTemplate(data.Machine)
	renderer, err := templateengines.GetRenderer(data.Machine)
	err = renderer.Render(template, data, boardsns)
	if err != nil {
		messages = append(messages, err.Error())
		return model.Response[string]{
			Success: false,
			Message: strings.Join(messages, "\n"),
			Data:    "",
		}
	}

	return model.Response[string]{
		Success: true,
		Message: strings.Join(messages, "\n"),
		Data:    "",
	}
}
