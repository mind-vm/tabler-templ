package metric

func (p GradientProps) color() string {
	if p.Color == "" {
		return "primary"
	}
	return p.Color
}

// tone is the colour of the icon and the bar: the gradient's own, where it is a Tabler colour.
func (p GradientProps) tone() string {
	switch c := p.color(); c {
	case "gold":
		return "yellow"
	case "rainbow":
		return "primary"
	default:
		return c
	}
}

func (p GradientProps) label() string {
	if p.ProgressLabel != "" {
		return p.ProgressLabel
	}
	return p.Title
}

func (p GradientProps) icon() string {
	if p.Icon == "" {
		return "ti-star"
	}
	return p.Icon
}
