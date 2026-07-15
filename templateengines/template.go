package templateengines

import "aoi/model"

type Renderer interface {
	Render(
		template string,
		req model.GenerateRequestObject,
		boards [][]string,
	) error
}
