package content

type Statistic struct {
	ID    string `json:"id"`
	Value string `json:"value"`
	Label string `json:"label"`
}

type Achievement struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type Experience struct {
	ID             string
	Title          string
	Company        string
	EmploymentType string
	StartDate      string
	EndDate        *string
	Description    string
	Statistics     []Statistic
	Achievements   []Achievement
	Technologies   []string
}

type Education struct {
	ID             string
	Degree         string
	Institution    string
	Specialisation string
	StartDate      string
	EndDate        *string
	Description    string
}

type Technology struct {
	ID    string
	Name  string
	Level string
}

type TechGroup struct {
	ID           string
	Name         string
	Color        string
	Technologies []Technology
}

type Profile struct {
	PrimaryStack []string
	TechGroups   []TechGroup
	Experiences  []Experience
	Education    []Education
}
