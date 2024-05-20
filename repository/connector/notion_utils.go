package connector

type DatabaseObjectResponse struct {
	Object string `json:"object"`
	ID     string `json:"id"`
	Title  []struct {
		PlainText string `json:"plain_text"`
	} `json:"title"`
}

type SearchResponse struct {
	Results []DatabaseObjectResponse `json:"results"`
}

type NotionRequest struct {
	Children []Block `json:"children"`
}

type Block struct {
	Object    string         `json:"object"`
	Type      string         `json:"type"`
	Paragraph *RichTextArray `json:"paragraph,omitempty"`
	Heading2  *RichTextArray `json:"heading_2,omitempty"`
}

type RichTextArray struct {
	RichText []RichText `json:"rich_text"`
}

type RichText struct {
	Type string      `json:"type"`
	Text TextContent `json:"text"`
}

type TextContent struct {
	Content string `json:"content"`
}

func CreateParagraphBlock(content string) Block {
	return Block{
		Type:      "paragraph",
		Object:    "block",
		Paragraph: createRichText(content),
	}
}

func CreateHeading2Block(content string) Block {
	return Block{
		Type:     "heading_2",
		Object:   "block",
		Heading2: createRichText(content),
	}
}

func createRichText(content string) *RichTextArray {
	return &RichTextArray{
		RichText: []RichText{
			{
				Type: "text",
				Text: TextContent{
					Content: content,
				},
			},
		},
	}
}
