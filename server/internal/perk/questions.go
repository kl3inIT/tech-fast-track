// Learned from the owner's earlier perk module, backend/.../perk/PerkAnswers.java,
// dto/PerkQuestionEntry.java and PerkClaims.java:163-189; changed: ported to Go, the questions read from
// perk_perks.questions, a refusal names the question it is about.

package perk

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"
)

// The types of a question.
const (
	QuestionText      = "text"
	QuestionParagraph = "paragraph"
	QuestionEmail     = "email"
	QuestionURL       = "url"
	QuestionPhone     = "phone"
	QuestionNumber    = "number"
	QuestionCountry   = "country"
	QuestionChoice    = "choice"
	QuestionChoices   = "choices"
	QuestionConsent   = "consent"
)

// consent is a ticked consent's answer.
const consent = "yes"

const (
	shortAnswerRunes = 200
	longAnswerRunes  = 2000
	urlAnswerRunes   = 2048
)

var (
	emailAnswer  = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
	urlAnswer    = regexp.MustCompile(`^https?://\S+$`)
	phoneAnswer  = regexp.MustCompile(`^\+?[0-9 ().-]{6,40}$`)
	numberAnswer = regexp.MustCompile(`^[0-9]{1,15}$`)
	spaces       = regexp.MustCompile(`\s+`)
)

// Question is one question a request answers, as perk_perks.questions keeps
// it. A question kept before types has only Multiline and AccountEmail, read
// as a paragraph or a line of text and as the email fill.
type Question struct {
	ID           string   `json:"id"`
	Label        string   `json:"label"`
	Type         string   `json:"type"         enum:"text,paragraph,email,url,phone,number,country,choice,choices,consent"`
	Help         *string  `json:"help"`
	Options      []string `json:"options"`
	Other        bool     `json:"other"`
	Required     bool     `json:"required"`
	Fill         *string  `json:"fill"         doc:"What fills the answer for the person, who may change it; this site fills email only"`
	Multiline    bool     `json:"multiline"`
	AccountEmail bool     `json:"accountEmail"`
}

func (q Question) normalize() Question {
	if q.Type == "" {
		q.Type = QuestionText
		if q.Multiline {
			q.Type = QuestionParagraph
		}
	}

	if q.Fill == nil && q.AccountEmail && q.Type != QuestionParagraph {
		email := QuestionEmail
		q.Fill = &email
	}

	q.Multiline = q.Type == QuestionParagraph
	q.AccountEmail = q.Fill != nil && *q.Fill == QuestionEmail

	if q.Options == nil {
		q.Options = []string{}
	}

	return q
}

// questionsOf reads a perk's questions; one without an id is not asked.
func questionsOf(raw []byte) ([]Question, error) {
	var in []Question
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &in); err != nil {
			return nil, fmt.Errorf("reading the questions: %w", err)
		}
	}

	out := make([]Question, 0, len(in))

	for _, q := range in {
		if q.ID != "" {
			out = append(out, q.normalize())
		}
	}

	return out, nil
}

// line is an answer on one line, trimmed.
func line(s string) string {
	return spaces.ReplaceAllString(strings.TrimSpace(s), " ")
}

// keptAnswer is the answer as it is kept, checked against the question's
// type; false when it does not hold.
func keptAnswer(q Question, answer string) (string, bool) {
	l := line(answer)

	switch q.Type {
	case QuestionParagraph:
		return answer, utf8.RuneCountInString(answer) <= longAnswerRunes
	case QuestionConsent:
		return consent, strings.EqualFold(l, consent)
	case QuestionChoice:
		return chosenAnswer(q, []string{l}, 1)
	case QuestionChoices:
		return chosenAnswer(q, strings.Split(answer, "\n"), len(q.Options)+1)
	default:
		return keptLine(q.Type, l)
	}
}

// keptLine is an answer of one line as it is kept, checked against its type.
func keptLine(kind, l string) (string, bool) {
	switch kind {
	case QuestionEmail:
		return l, utf8.RuneCountInString(l) <= shortAnswerRunes && emailAnswer.MatchString(l)
	case QuestionURL:
		return l, utf8.RuneCountInString(l) <= urlAnswerRunes && urlAnswer.MatchString(l)
	case QuestionPhone:
		return l, phoneAnswer.MatchString(l)
	case QuestionNumber:
		return l, numberAnswer.MatchString(l)
	case QuestionCountry:
		code := strings.ToUpper(l)
		r, err := language.ParseRegion(code)

		return code, err == nil && len(code) == 2 && r.IsCountry()
	default:
		return l, utf8.RuneCountInString(l) <= shortAnswerRunes
	}
}

// chosenAnswer is the options picked in the question's order, one a line,
// and a typed answer last when the question takes one.
func chosenAnswer(q Question, picked []string, most int) (string, bool) {
	chosen := map[string]bool{}
	typed := ""

	for _, given := range picked {
		l := line(given)
		if l == "" {
			continue
		}

		option := ""

		for _, offered := range q.Options {
			if strings.EqualFold(offered, l) {
				option = offered

				break
			}
		}

		switch {
		case option != "":
			chosen[option] = true
		case q.Other && typed == "" && utf8.RuneCountInString(l) <= shortAnswerRunes:
			typed = l
		default:
			return "", false
		}
	}

	kept := []string{}

	for _, o := range q.Options {
		if chosen[o] {
			kept = append(kept, o)
		}
	}

	if typed != "" {
		kept = append(kept, typed)
	}

	return strings.Join(kept, "\n"), len(kept) > 0 && len(kept) <= most
}

// checkAnswers is the answers kept for a request: each question's, checked
// against its type. An answer to no question, a required one missing or one
// that does not hold is refused, naming the question.
func checkAnswers(questions []Question, given map[string]string) (map[string]string, error) {
	asked := make(map[string]bool, len(questions))
	for _, q := range questions {
		asked[q.ID] = true
	}

	for id := range given {
		if !asked[id] {
			return nil, ErrAnswersInvalid
		}
	}

	kept := map[string]string{}

	for _, q := range questions {
		answer := strings.TrimSpace(given[q.ID])
		if answer == "" {
			if q.Required {
				return nil, answersInvalid(q.Label, true)
			}

			continue
		}

		checked, ok := keptAnswer(q, answer)
		if !ok {
			return nil, answersInvalid(q.Label, false)
		}

		kept[q.ID] = checked
	}

	return kept, nil
}

// shownAnswer is an answer as a download writes it: a country by its English
// name, any other answer as it is kept.
func shownAnswer(q Question, answer string) string {
	if q.Type != QuestionCountry || answer == "" {
		return answer
	}

	r, err := language.ParseRegion(answer)
	if err != nil {
		return answer
	}

	if name := display.English.Regions().Name(r); name != "" {
		return name
	}

	return answer
}
