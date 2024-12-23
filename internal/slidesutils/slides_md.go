package slidesutils

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/api/slides/v1"
)

func (p *Presentation) GetAllContentMD(ctx context.Context) (string, error) {
	var output strings.Builder
	slideNumber := 0
	for slide := range p.Slides() {
		content := make([]string, 3)
		// BUG for an unknown reason (yet) sometimes the slides seems to be garbage collected
		if slide == nil {
			continue
		}
		for _, element := range slide.PageElements {
			if element.Shape != nil && element.Shape.Text != nil && element.Shape.Placeholder != nil {
				textContent := extractTextFromShape(element.Shape.Text)
				switch element.Shape.Placeholder.Type {
				case "TITLE":
					content[0] = textContent
				case "SUBTITLE":
					content[1] = textContent
				case "BODY":
					content[2] = textContent
				default:
					content = append(content, textContent)
				}
			}
		}
		if content[0] == "" && content[1] == "" && len(content[2]) < 50 {
			output.WriteString(fmt.Sprintf("# %v\n", content[2]))
		}
		if content[0] == "" {
			content[0] = "Slide " + strconv.Itoa(slideNumber)
		}
		output.WriteString(fmt.Sprintf("## %v\n", content[0]))

		if content[1] != "" {
			output.WriteString(fmt.Sprintf("### %v\n", content[0]))
		}
		for i := 2; i < len(content); i++ {
			output.WriteString(fmt.Sprintf("%v\n", content[i]))
		}

	}
	return output.String(), nil
}

// extractTextFromShape extracts text from a shape's text content.
func extractTextFromShape(text *slides.TextContent) string {
	var result string
	for _, textElement := range text.TextElements {
		if textElement.TextRun != nil {
			result += textElement.TextRun.Content
		}
	}
	return result
}
