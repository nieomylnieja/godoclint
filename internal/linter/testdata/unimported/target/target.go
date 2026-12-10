package target

type Widget struct {
	Name         string
	privateField string
}

func (*Widget) Work() {}

type privateWidget struct{}

func (*privateWidget) Work() {}

func privateFunc() {}
