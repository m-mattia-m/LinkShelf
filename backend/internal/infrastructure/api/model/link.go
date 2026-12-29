package model

type Link struct {
	Id    string `json:"id" bson:"id"`
	Order int    `json:"order" bson:"order"`
	LinkBase
}

// Types of a list item inside a section.
const (
	LinkTypeLink   = "link"
	LinkTypeText   = "text"
	LinkTypeSpacer = "spacer"
)

type LinkBase struct {
	Type      string  `json:"type,omitempty" bson:"type" required:"false" enum:"link,text,spacer" doc:"What the item is. Defaults to link."`
	Title     string  `json:"title" bson:"title" required:"false" doc:"Required for a link."`
	Link      string  `json:"link" bson:"link" required:"false" doc:"Required for a link."`
	Icon      string  `json:"icon" bson:"icon" required:"false"`
	Color     string  `json:"color" bson:"color" required:"false" doc:"Background of a link, or the color of a spacer line."`
	Content   string  `json:"content,omitempty" bson:"content" required:"false" maxLength:"2000" doc:"The text of a text block, a restricted subset of Markdown: bold, italic and links."`
	Spacer    *Spacer `json:"spacer,omitempty" bson:"spacer" required:"false" doc:"How a spacer looks. Only used for a spacer."`
	SectionId string  `json:"sectionId" bson:"sectionId" required:"true"`
}

// Spacer describes a spacer block: empty space, or a horizontal or vertical line.
type Spacer struct {
	Variant     string `json:"variant" bson:"variant" required:"true" enum:"empty,line"`
	Orientation string `json:"orientation,omitempty" bson:"orientation" required:"false" enum:"horizontal,vertical"`
	LineStyle   string `json:"lineStyle,omitempty" bson:"lineStyle" required:"false" enum:"solid,dotted"`
	Thickness   int    `json:"thickness,omitempty" bson:"thickness" required:"false" minimum:"1" maximum:"16" doc:"Line thickness in pixels."`
	Size        int    `json:"size,omitempty" bson:"size" required:"false" minimum:"1" maximum:"320" doc:"Width of a horizontal line, length of a vertical one, or height of the empty space. 8 to 320 in pixels, 1 to 100 in percent."`
	SizeUnit    string `json:"sizeUnit,omitempty" bson:"sizeUnit" required:"false" enum:"px,percent" doc:"Unit of size, px by default. percent, of the page's width, only works for a horizontal line."`
}

// LinkOrderItem is one entry of a batch reorder request.
type LinkOrderItem struct {
	Id    string `json:"id" bson:"id" required:"true"`
	Order int    `json:"order" bson:"order" required:"true"`
}

type LinkOrderRequestBody struct {
	Links []LinkOrderItem `json:"links" bson:"links" required:"true"`
}

type LinkOrderRequest struct {
	Body LinkOrderRequestBody `json:"body" bson:"body"`
}

// LinkOrderFailure reports why one item of a batch reorder was not saved.
type LinkOrderFailure struct {
	Id     string `json:"id" bson:"id"`
	Reason string `json:"reason" bson:"reason"`
}

type LinkOrderResponseBody struct {
	Failures []LinkOrderFailure `json:"failures" bson:"failures"`
}

type LinkOrderResponse struct {
	Body LinkOrderResponseBody `json:"body" bson:"body"`
}

type LinkRequestBody struct {
	Body LinkBase `json:"body" bson:"body"`
}

type LinkRequestFilter struct {
	LinkRequestShelfFilter
	LinkId string `path:"linkId"`
}

type LinkRequestShelfFilter struct {
	ShelfId string `query:"shelfId"`
}

type LinkFilterFilterAndBody struct {
	LinkRequestFilter
	Body LinkBase `json:"body" bson:"body"`
}

type LinkResponse struct {
	Body Link `json:"body" bson:"body"`
}

type LinkResponseList struct {
	Body []Link `json:"body" bson:"body"`
}
