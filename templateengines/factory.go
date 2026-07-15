package templateengines

import "fmt"

func GetRenderer(machine string) (Renderer, error) {

	switch machine {

	case "HOLLY":
		return &HollyRenderer{}, nil

	case "JUTZE-V1":
		return &JutzeV1Renderer{}, nil

	case "TRI":
		return &TRIRenderer{}, nil

	case "SPI-KY":
		return &SPIKYRenderer{}, nil
	}

	return nil, fmt.Errorf("unsupported machine: %s", machine)
}
