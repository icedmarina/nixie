package nixie

type Command struct {
	Name        string                `json:"name"`
	Aliases     []string              `json:"aliases"`
	Description string                `json:"description"`
	Usage       string                `json:"usage"`
	Execute     func(e *Message) bool `json:"-"`
}
