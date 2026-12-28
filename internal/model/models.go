package model

import (
	"net/url"
	"strings"
)

const (
	StatusTodo       = "todo"
	StatusToComplete = "tocomplete"
	StatusDone       = "done"
)

// InterviewSectionSpec defines the 6 Community Edition main-character interview sections.
type InterviewSectionSpec struct {
	Key           string
	QuestionCount int
}

var MainCharacterInterviewSections = []InterviewSectionSpec{
	{Key: "personaldata", QuestionCount: 13},
	{Key: "physionomy", QuestionCount: 24},
	{Key: "behaviors", QuestionCount: 12},
	{Key: "sociology", QuestionCount: 11},
	{Key: "psychology", QuestionCount: 67},
	{Key: "ideas", QuestionCount: 18},
}

// POVTypes lists all supported Point of View codes from Bibisco.
var POVTypes = []string{
	"1stOnMajor",
	"1stOnMinor",
	"3rdLimited",
	"3rdOmniscient",
	"3rdObjective",
	"2nd",
}

// POVRequiresCharacter returns true if the POV type expects a POV character.
func POVRequiresCharacter(povType string) bool {
	return povType == "1stOnMajor" || povType == "1stOnMinor" || povType == "3rdLimited"
}

// ComputeRollupStatus mirrors Bibisco's task status aggregation rule:
// all todo -> todo; all done -> done; otherwise -> tocomplete.
func ComputeRollupStatus(statuses []string) string {
	if len(statuses) == 0 {
		return StatusTodo
	}
	allTodo := true
	allDone := true
	for _, s := range statuses {
		if s != StatusTodo {
			allTodo = false
		}
		if s != StatusDone {
			allDone = false
		}
	}
	if allTodo {
		return StatusTodo
	}
	if allDone {
		return StatusDone
	}
	return StatusToComplete
}

type ProjectMeta struct {
	ProjectUUID     string `json:"projectUuid"`
	Name            string `json:"name"`
	Author          string `json:"author"`
	Language        string `json:"language"`
	BibisgoVersion  string `json:"bibisgoVersion"`
	WordCountMode   string `json:"wordCountMode"`
	LastSceneTime   string `json:"lastSceneTime"`
	CreatedAt       string `json:"createdAt"`
	UpdatedAt       string `json:"updatedAt"`
}

type ProjectSummary struct {
	Meta                 ProjectMeta
	SectionsCount        int
	ChaptersCount        int
	ScenesCount          int
	TotalWords           int
	TotalCharacters      int
	MainCharactersCount  int
	SecondaryCharsCount  int
	LocationsCount       int
	FoodsCount           int
	StrandsCount         int
	ArchitectureComplete int
}

type ArchitectureItem struct {
	Type       string `json:"type"` // premise, fabula, setting
	HTML       string `json:"html"`
	Status     string `json:"status"`
	Words      int    `json:"words"`
	Characters int    `json:"characters"`
	UpdatedAt  string `json:"updatedAt"`
}

type Strand struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Position    int    `json:"position"`
	Status      string `json:"status"`
	Words       int    `json:"words"`
	Characters  int    `json:"characters"`
	UpdatedAt   string `json:"updatedAt"`
}

type Section struct {
	ID              int64     `json:"id"`
	Title           string    `json:"title"`
	Subtitle        string    `json:"subtitle"`
	Description     string    `json:"description"`
	Position        int       `json:"position"`
	UpdatedAt       string    `json:"updatedAt"`
	Chapters        []Chapter `json:"chapters,omitempty"`
	TotalWords      int       `json:"totalWords"`
	TotalCharacters int       `json:"totalCharacters"`
}

type Chapter struct {
	ID               int64   `json:"id"`
	SectionID        *int64  `json:"sectionId,omitempty"`
	SectionTitle     string  `json:"sectionTitle,omitempty"`
	SectionSubtitle  string  `json:"sectionSubtitle,omitempty"`
	Title            string  `json:"title"`
	Position         int     `json:"position"`
	Status           string  `json:"status"`
	Words            int     `json:"words"`
	Characters       int     `json:"characters"`
	ReasonHTML       string  `json:"reasonHtml"`
	ReasonStatus     string  `json:"reasonStatus"`
	ReasonWords      int     `json:"reasonWords"`
	ReasonCharacters int     `json:"reasonCharacters"`
	ReasonUpdatedAt  string  `json:"reasonUpdatedAt"`
	NotesHTML        string  `json:"notesHtml"`
	NotesWords       int     `json:"notesWords"`
	NotesCharacters  int     `json:"notesCharacters"`
	NotesUpdatedAt   string  `json:"notesUpdatedAt"`
	UpdatedAt        string  `json:"updatedAt"`
	Scenes           []Scene `json:"scenes,omitempty"`
}

type Scene struct {
	ID               int64           `json:"id"`
	ChapterID        int64           `json:"chapterId"`
	Title            string          `json:"title"`
	Position         int             `json:"position"`
	ActiveRevisionNo int             `json:"activeRevisionNo"`
	Status           string          `json:"status"`
	Words            int             `json:"words"`
	Characters       int             `json:"characters"`
	UpdatedAt        string          `json:"updatedAt"`
	ActiveRevision   *SceneRevision  `json:"activeRevision,omitempty"`
	Revisions        []SceneRevision `json:"revisions,omitempty"`
}

type CharacterRef struct {
	Kind string `json:"kind"` // "main" or "secondary"
	ID   int64  `json:"id"`
	Name string `json:"name,omitempty"`
}

type SceneRevision struct {
	ID               int64          `json:"id"`
	SceneID          int64          `json:"sceneId"`
	RevisionNo       int            `json:"revisionNo"`
	HTML             string         `json:"html"`
	Words            int            `json:"words"`
	Characters       int            `json:"characters"`
	LocationID       *int64         `json:"locationId,omitempty"`
	LocationName     string         `json:"locationName,omitempty"`
	POVType          string         `json:"povType"`
	POVCharacterKind string         `json:"povCharacterKind"`
	POVCharacterID   *int64         `json:"povCharacterId,omitempty"`
	POVCharacterName string         `json:"povCharacterName,omitempty"`
	SceneTime        string         `json:"sceneTime"`
	TimeGregorian    bool           `json:"timeGregorian"`
	CharacterRefs    []CharacterRef `json:"characterRefs,omitempty"`
	StrandIDs        []int64        `json:"strandIds,omitempty"`
	CreatedAt        string         `json:"createdAt"`
	UpdatedAt        string         `json:"updatedAt"`
}

type MainCharacter struct {
	ID               int64              `json:"id"`
	Name             string             `json:"name"`
	ProfileImage     string             `json:"profileImage"`
	Position         int                `json:"position"`
	Status           string             `json:"status"`
	Words            int                `json:"words"`
	Characters       int                `json:"characters"`
	LifeBeforeHTML   string             `json:"lifeBeforeHtml"`
	LifeBeforeStatus string             `json:"lifeBeforeStatus"`
	LifeBeforeWords  int                `json:"lifeBeforeWords"`
	LifeBeforeChars  int                `json:"lifeBeforeChars"`
	ConflictHTML     string             `json:"conflictHtml"`
	ConflictStatus   string             `json:"conflictStatus"`
	ConflictWords    int                `json:"conflictWords"`
	ConflictChars    int                `json:"conflictChars"`
	EvolutionHTML    string             `json:"evolutionHtml"`
	EvolutionStatus  string             `json:"evolutionStatus"`
	EvolutionWords   int                `json:"evolutionWords"`
	EvolutionChars   int                `json:"evolutionChars"`
	UpdatedAt        string             `json:"updatedAt"`
	Ocean            OceanProfile       `json:"ocean"`
	Sections         []InterviewSection `json:"sections,omitempty"`
	Images           []EntityImage      `json:"images,omitempty"`
}

// OceanProfile stores the Big Five (OCEAN) personality scores (0-100) and optional trait notes.
type OceanProfile struct {
	Configured            bool   `json:"configured"`
	Openness              int    `json:"openness"`
	Conscientiousness     int    `json:"conscientiousness"`
	Extraversion          int    `json:"extraversion"`
	Agreeableness         int    `json:"agreeableness"`
	Neuroticism           int    `json:"neuroticism"`
	OpennessNote          string `json:"opennessNote"`
	ConscientiousnessNote string `json:"conscientiousnessNote"`
	ExtraversionNote      string `json:"extraversionNote"`
	AgreeablenessNote     string `json:"agreeablenessNote"`
	NeuroticismNote       string `json:"neuroticismNote"`
	UpdatedAt             string `json:"updatedAt"`
}

type InterviewSection struct {
	CharacterID     int64             `json:"characterId"`
	SectionKey      string            `json:"sectionKey"`
	FreeTextEnabled bool              `json:"freeTextEnabled"`
	FreeTextHTML    string            `json:"freeTextHtml"`
	FreeTextWords   int               `json:"freeTextWords"`
	FreeTextChars   int               `json:"freeTextChars"`
	Status          string            `json:"status"`
	Answers         []InterviewAnswer `json:"answers,omitempty"`
}

type InterviewAnswer struct {
	CharacterID   int64  `json:"characterId"`
	SectionKey    string `json:"sectionKey"`
	QuestionIndex int    `json:"questionIndex"`
	AnswerHTML    string `json:"answerHtml"`
	Words         int    `json:"words"`
	Characters    int    `json:"characters"`
}

type SecondaryCharacter struct {
	ID           int64         `json:"id"`
	Name         string        `json:"name"`
	Description  string        `json:"description"`
	ProfileImage string        `json:"profileImage"`
	Position     int           `json:"position"`
	Status       string        `json:"status"`
	Words        int           `json:"words"`
	Characters   int           `json:"characters"`
	UpdatedAt    string        `json:"updatedAt"`
	Images       []EntityImage `json:"images,omitempty"`
}

type Location struct {
	ID              int64         `json:"id"`
	ParentID        *int64        `json:"parentId,omitempty"`
	ParentName      string        `json:"parentName,omitempty"`
	Location        string        `json:"location"`
	Nation          string        `json:"nation"`
	State           string        `json:"state"`
	City            string        `json:"city"`
	Address         string        `json:"address"`
	PostalCode      string        `json:"postalCode"`
	Phone           string        `json:"phone"`
	Coordinates     string        `json:"coordinates"`
	What3Words      string        `json:"what3words"`
	BuildingPurpose string        `json:"buildingPurpose"`
	SettingType     string        `json:"settingType"` // "", "interior", "exterior", "both"
	Description     string        `json:"description"`
	ProfileImage    string        `json:"profileImage"`
	Position        int           `json:"position"`
	Status          string        `json:"status"`
	Words           int           `json:"words"`
	Characters      int           `json:"characters"`
	UpdatedAt       string        `json:"updatedAt"`
	Images          []EntityImage `json:"images,omitempty"`
	SubLocations    []Location    `json:"subLocations,omitempty"`
}

// CleanWhat3Words strips any leading slashes or whitespace from a what3words address.
func (l Location) CleanWhat3Words() string {
	s := strings.TrimSpace(l.What3Words)
	s = strings.TrimLeft(s, "/")
	return strings.TrimSpace(s)
}

// GoogleMapsURL returns a Google Maps URL for the location's geographic coordinates (or empty if unset).
func (l Location) GoogleMapsURL() string {
	c := strings.TrimSpace(l.Coordinates)
	if c == "" {
		return ""
	}
	return "https://www.google.com/maps/search/?api=1&query=" + url.QueryEscape(c)
}

// What3WordsURL returns a what3words.com URL for the location's 3-word address (or empty if unset).
func (l Location) What3WordsURL() string {
	w := l.CleanWhat3Words()
	if w == "" {
		return ""
	}
	return "https://what3words.com/" + url.PathEscape(w)
}

func (l Location) FullName() string {
	parts := make([]string, 0, 4)
	for _, s := range []string{l.Nation, l.State, l.City, l.Location} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	out := ""
	for i, p := range parts {
		if i > 0 {
			out += ", "
		}
		out += p
	}
	return out
}

// Food represents a dish, drink, banquet, or culinary tradition inside the novel's world.
type Food struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	Category          string `json:"category"`          // e.g. Main Dish, Pastry, Drink, Feast, Street Food, Holiday Food
	Origin            string `json:"origin"`            // Culture, region, or household origin
	SensoryNotes      string `json:"sensoryNotes"`      // Taste, aroma, texture, visual appeal
	StorySignificance string `json:"storySignificance"` // Character ties, symbolism, class/mood signal
	RecipeNotes       string `json:"recipeNotes"`       // Ingredients & preparation notes / optional recipe
	Description       string `json:"description"`       // Rich HTML story notes
	Position          int    `json:"position"`
	Status            string `json:"status"`
	Words             int    `json:"words"`
	Characters        int    `json:"characters"`
	UpdatedAt         string `json:"updatedAt"`
}

type EntityImage struct {
	ID         int64  `json:"id"`
	EntityType string `json:"entityType"`
	EntityID   int64  `json:"entityId"`
	Name       string `json:"name"`
	Filename   string `json:"filename"`
	Position   int    `json:"position"`
	CreatedAt  string `json:"createdAt"`
}

type BackupRecord struct {
	ID        int64  `json:"id"`
	Filename  string `json:"filename"`
	CreatedAt string `json:"createdAt"`
}
