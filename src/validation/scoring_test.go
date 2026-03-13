package validation

import "testing"

func TestGetGradeValidScores(t *testing.T) {
	for score := 1; score <= 10; score++ {
		grade, err := GetGrade(score)
		if err != nil {
			t.Errorf("GetGrade(%d) error: %v", score, err)
			continue
		}
		if grade.Score != score {
			t.Errorf("GetGrade(%d).Score = %d", score, grade.Score)
		}
		if grade.Description == "" {
			t.Errorf("GetGrade(%d).Description is empty", score)
		}
	}
}

func TestGetGradeInvalidScores(t *testing.T) {
	for _, score := range []int{0, -1, 11, 100, -100} {
		_, err := GetGrade(score)
		if err == nil {
			t.Errorf("GetGrade(%d) should return error", score)
		}
	}
}

func TestGradeDescriptionsUnique(t *testing.T) {
	seen := make(map[string]int)
	for score := 1; score <= 10; score++ {
		grade, _ := GetGrade(score)
		if prev, ok := seen[grade.Description]; ok {
			t.Errorf("scores %d and %d have the same description: %q", prev, score, grade.Description)
		}
		seen[grade.Description] = score
	}
}
