package sample

import (
	"context"

	"bibisgo/internal/model"
	"bibisgo/internal/service"
)

// mainCharSheet defines a complete, richly detailed Bibis-go main character profile:
// structured Q&A answers for Personal Data (all 13 questions), rich free-text profiles
// for the other 5 interview sections, and all 3 Character Arc sections.
type mainCharSheet struct {
	Name       string
	PersonalQA map[int]string // question index 0..12 -> HTML answer
	Physionomy string
	Behaviors  string
	Sociology  string
	Psychology string
	Ideas      string
	LifeBefore string
	Conflict   string
	Evolution  string
	Ocean      *model.OceanProfile
	Keywords   []string
}

func populateMainCharacter(ctx context.Context, charSvc *service.CharacterService, spec mainCharSheet) (*model.MainCharacter, error) {
	c, err := charSvc.CreateMain(ctx, spec.Name)
	if err != nil {
		return nil, err
	}
	if len(spec.PersonalQA) > 0 {
		for qi, ans := range spec.PersonalQA {
			_ = charSvc.SaveMainInterviewAnswer(ctx, c.ID, "personaldata", qi, ans, model.StatusDone)
		}
	}
	if spec.Physionomy != "" {
		_ = charSvc.SaveMainInterviewFreeText(ctx, c.ID, "physionomy", true, spec.Physionomy, model.StatusDone)
	}
	if spec.Behaviors != "" {
		_ = charSvc.SaveMainInterviewFreeText(ctx, c.ID, "behaviors", true, spec.Behaviors, model.StatusDone)
	}
	if spec.Sociology != "" {
		_ = charSvc.SaveMainInterviewFreeText(ctx, c.ID, "sociology", true, spec.Sociology, model.StatusDone)
	}
	if spec.Psychology != "" {
		_ = charSvc.SaveMainInterviewFreeText(ctx, c.ID, "psychology", true, spec.Psychology, model.StatusDone)
	}
	if spec.Ideas != "" {
		_ = charSvc.SaveMainInterviewFreeText(ctx, c.ID, "ideas", true, spec.Ideas, model.StatusDone)
	}
	if spec.LifeBefore != "" {
		_, _ = charSvc.SaveMainNarrativeSection(ctx, c.ID, "lifebeforestorybeginning", spec.LifeBefore, model.StatusDone)
	}
	if spec.Conflict != "" {
		_, _ = charSvc.SaveMainNarrativeSection(ctx, c.ID, "conflict", spec.Conflict, model.StatusDone)
	}
	if spec.Evolution != "" {
		_, _ = charSvc.SaveMainNarrativeSection(ctx, c.ID, "evolutionduringthestory", spec.Evolution, model.StatusDone)
	}
	if spec.Ocean != nil {
		_, _ = charSvc.SaveMainOcean(ctx, c.ID, *spec.Ocean)
	}
	return charSvc.GetMain(ctx, c.ID)
}

type sampleFoodSpec struct {
	Name              string
	Category          string
	Origin            string
	SensoryNotes      string
	StorySignificance string
	RecipeNotes       string
	HTML              string
}

func populateSampleFoods(ctx context.Context, mgr *service.Manager, items []sampleFoodSpec) {
	foodSvc := service.NewFoodService(mgr)
	for _, it := range items {
		f, err := foodSvc.Create(ctx, it.Name, it.Category, it.Origin)
		if err != nil {
			continue
		}
		_, _ = foodSvc.Update(ctx, f.ID, service.FoodInput{
			Name:              it.Name,
			Category:          it.Category,
			Origin:            it.Origin,
			SensoryNotes:      it.SensoryNotes,
			StorySignificance: it.StorySignificance,
			RecipeNotes:       it.RecipeNotes,
			HTML:              it.HTML,
			Status:            model.StatusDone,
		})
	}
}
