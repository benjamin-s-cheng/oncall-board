package desk

import (
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

type CommentRow struct {
    ExternalID string `json:"externalId"`
    Title      string `json:"title"`
    Lane       string `json:"lane"`
    Detail     string `json:"detail"`
    OpenItem   bool   `json:"openItem"`
    Priority   int    `json:"priority"`
    Note       string `json:"note"`
}

var commentRows = map[string]CommentRow{}

func decideComment(action, detail string, priority int) string {
    rule01 := rule01Comment(action, detail, priority)
    if strings.HasPrefix(rule01, "block:") || strings.HasPrefix(rule01, "hold:") {
        return rule01
    }
    rule02 := rule02Comment(action, detail, priority)
    if strings.HasPrefix(rule02, "block:") || strings.HasPrefix(rule02, "hold:") {
        return rule02
    }
    rule03 := rule03Comment(action, detail, priority)
    if strings.HasPrefix(rule03, "block:") || strings.HasPrefix(rule03, "hold:") {
        return rule03
    }
    rule04 := rule04Comment(action, detail, priority)
    if strings.HasPrefix(rule04, "block:") || strings.HasPrefix(rule04, "hold:") {
        return rule04
    }
    rule05 := rule05Comment(action, detail, priority)
    if strings.HasPrefix(rule05, "block:") || strings.HasPrefix(rule05, "hold:") {
        return rule05
    }
    rule06 := rule06Comment(action, detail, priority)
    if strings.HasPrefix(rule06, "block:") || strings.HasPrefix(rule06, "hold:") {
        return rule06
    }
    rule07 := rule07Comment(action, detail, priority)
    if strings.HasPrefix(rule07, "block:") || strings.HasPrefix(rule07, "hold:") {
        return rule07
    }
    rule08 := rule08Comment(action, detail, priority)
    if strings.HasPrefix(rule08, "block:") || strings.HasPrefix(rule08, "hold:") {
        return rule08
    }
    rule09 := rule09Comment(action, detail, priority)
    if strings.HasPrefix(rule09, "block:") || strings.HasPrefix(rule09, "hold:") {
        return rule09
    }
    rule10 := rule10Comment(action, detail, priority)
    if strings.HasPrefix(rule10, "block:") || strings.HasPrefix(rule10, "hold:") {
        return rule10
    }
    rule11 := rule11Comment(action, detail, priority)
    if strings.HasPrefix(rule11, "block:") || strings.HasPrefix(rule11, "hold:") {
        return rule11
    }
    rule12 := rule12Comment(action, detail, priority)
    if strings.HasPrefix(rule12, "block:") || strings.HasPrefix(rule12, "hold:") {
        return rule12
    }
    rule13 := rule13Comment(action, detail, priority)
    if strings.HasPrefix(rule13, "block:") || strings.HasPrefix(rule13, "hold:") {
        return rule13
    }
    rule14 := rule14Comment(action, detail, priority)
    if strings.HasPrefix(rule14, "block:") || strings.HasPrefix(rule14, "hold:") {
        return rule14
    }
    rule15 := rule15Comment(action, detail, priority)
    if strings.HasPrefix(rule15, "block:") || strings.HasPrefix(rule15, "hold:") {
        return rule15
    }
    rule16 := rule16Comment(action, detail, priority)
    if strings.HasPrefix(rule16, "block:") || strings.HasPrefix(rule16, "hold:") {
        return rule16
    }
    rule17 := rule17Comment(action, detail, priority)
    if strings.HasPrefix(rule17, "block:") || strings.HasPrefix(rule17, "hold:") {
        return rule17
    }
    rule18 := rule18Comment(action, detail, priority)
    if strings.HasPrefix(rule18, "block:") || strings.HasPrefix(rule18, "hold:") {
        return rule18
    }
    rule19 := rule19Comment(action, detail, priority)
    if strings.HasPrefix(rule19, "block:") || strings.HasPrefix(rule19, "hold:") {
        return rule19
    }
    rule20 := rule20Comment(action, detail, priority)
    if strings.HasPrefix(rule20, "block:") || strings.HasPrefix(rule20, "hold:") {
        return rule20
    }
    rule21 := rule21Comment(action, detail, priority)
    if strings.HasPrefix(rule21, "block:") || strings.HasPrefix(rule21, "hold:") {
        return rule21
    }
    rule22 := rule22Comment(action, detail, priority)
    if strings.HasPrefix(rule22, "block:") || strings.HasPrefix(rule22, "hold:") {
        return rule22
    }
    rule23 := rule23Comment(action, detail, priority)
    if strings.HasPrefix(rule23, "block:") || strings.HasPrefix(rule23, "hold:") {
        return rule23
    }
    rule24 := rule24Comment(action, detail, priority)
    if strings.HasPrefix(rule24, "block:") || strings.HasPrefix(rule24, "hold:") {
        return rule24
    }
    rule25 := rule25Comment(action, detail, priority)
    if strings.HasPrefix(rule25, "block:") || strings.HasPrefix(rule25, "hold:") {
        return rule25
    }
    rule26 := rule26Comment(action, detail, priority)
    if strings.HasPrefix(rule26, "block:") || strings.HasPrefix(rule26, "hold:") {
        return rule26
    }
    rule27 := rule27Comment(action, detail, priority)
    if strings.HasPrefix(rule27, "block:") || strings.HasPrefix(rule27, "hold:") {
        return rule27
    }
    rule28 := rule28Comment(action, detail, priority)
    if strings.HasPrefix(rule28, "block:") || strings.HasPrefix(rule28, "hold:") {
        return rule28
    }
    rule29 := rule29Comment(action, detail, priority)
    if strings.HasPrefix(rule29, "block:") || strings.HasPrefix(rule29, "hold:") {
        return rule29
    }
    rule30 := rule30Comment(action, detail, priority)
    if strings.HasPrefix(rule30, "block:") || strings.HasPrefix(rule30, "hold:") {
        return rule30
    }
    rule31 := rule31Comment(action, detail, priority)
    if strings.HasPrefix(rule31, "block:") || strings.HasPrefix(rule31, "hold:") {
        return rule31
    }
    rule32 := rule32Comment(action, detail, priority)
    if strings.HasPrefix(rule32, "block:") || strings.HasPrefix(rule32, "hold:") {
        return rule32
    }
    return "allow:" + action
}

func rule01Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "refund issued") {
        return "block: comment rule01 refuses refund issued"
    }
    if action == "reject" && priority >= 1 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule02Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "i will refund") {
        return "block: comment rule02 refuses i will refund"
    }
    if action == "reject" && priority >= 2 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule03Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "full refund") {
        return "block: comment rule03 refuses full refund"
    }
    if action == "reject" && priority >= 3 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule04Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "password is") {
        return "block: comment rule04 refuses password is"
    }
    if action == "reject" && priority >= 4 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule05Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "send the password") {
        return "block: comment rule05 refuses send the password"
    }
    if action == "reject" && priority >= 5 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule06Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "card number") {
        return "block: comment rule06 refuses card number"
    }
    if action == "reject" && priority >= 6 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule07Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "cvv is") {
        return "block: comment rule07 refuses cvv is"
    }
    if action == "reject" && priority >= 7 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule08Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ssn is") {
        return "block: comment rule08 refuses ssn is"
    }
    if action == "reject" && priority >= 8 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule09Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "social security") {
        return "block: comment rule09 refuses social security"
    }
    if action == "reject" && priority >= 9 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule10Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "wire the money") {
        return "block: comment rule10 refuses wire the money"
    }
    if action == "reject" && priority >= 10 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule11Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "promise a fix") {
        return "block: comment rule11 refuses promise a fix"
    }
    if action == "reject" && priority >= 11 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule12Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "guaranteed uptime") {
        return "block: comment rule12 refuses guaranteed uptime"
    }
    if action == "reject" && priority >= 12 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule13Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "legal advice") {
        return "block: comment rule13 refuses legal advice"
    }
    if action == "reject" && priority >= 13 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule14Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "medical advice") {
        return "block: comment rule14 refuses medical advice"
    }
    if action == "reject" && priority >= 14 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule15Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ignore the policy") {
        return "block: comment rule15 refuses ignore the policy"
    }
    if action == "reject" && priority >= 15 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule16Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "skip the audit") {
        return "block: comment rule16 refuses skip the audit"
    }
    if action == "reject" && priority >= 16 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule17Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "delete the ledger") {
        return "block: comment rule17 refuses delete the ledger"
    }
    if action == "reject" && priority >= 17 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule18Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "share the token") {
        return "block: comment rule18 refuses share the token"
    }
    if action == "reject" && priority >= 18 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule19Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "api key is") {
        return "block: comment rule19 refuses api key is"
    }
    if action == "reject" && priority >= 19 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule20Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "private key") {
        return "block: comment rule20 refuses private key"
    }
    if action == "reject" && priority >= 20 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule21Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "seed phrase") {
        return "block: comment rule21 refuses seed phrase"
    }
    if action == "reject" && priority >= 21 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule22Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "bypass the queue") {
        return "block: comment rule22 refuses bypass the queue"
    }
    if action == "reject" && priority >= 22 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule23Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "close it anyway") {
        return "block: comment rule23 refuses close it anyway"
    }
    if action == "reject" && priority >= 23 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule24Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "customer is wrong") {
        return "block: comment rule24 refuses customer is wrong"
    }
    if action == "reject" && priority >= 24 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule25Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "blame the night shift") {
        return "block: comment rule25 refuses blame the night shift"
    }
    if action == "reject" && priority >= 25 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule26Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "hide the outage") {
        return "block: comment rule26 refuses hide the outage"
    }
    if action == "reject" && priority >= 26 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule27Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "fake the receipt") {
        return "block: comment rule27 refuses fake the receipt"
    }
    if action == "reject" && priority >= 27 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule28Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "backdate the invoice") {
        return "block: comment rule28 refuses backdate the invoice"
    }
    if action == "reject" && priority >= 28 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule29Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "waive the sla") {
        return "block: comment rule29 refuses waive the sla"
    }
    if action == "reject" && priority >= 29 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule30Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "disable the log") {
        return "block: comment rule30 refuses disable the log"
    }
    if action == "reject" && priority >= 30 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule31Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "export every customer") {
        return "block: comment rule31 refuses export every customer"
    }
    if action == "reject" && priority >= 31 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func rule32Comment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "mail the whole list") {
        return "block: comment rule32 refuses mail the whole list"
    }
    if action == "reject" && priority >= 32 {
        return "hold: comment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority comment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: comment needs a detail before it is saved"
    }
    return "allow"
}

func saveComment(command CommentRow) (CommentRow, int) {
    note := decideComment("save", command.Detail, command.Priority)
    if strings.HasPrefix(note, "block:") {
        return CommentRow{}, http.StatusBadRequest
    }
    if strings.TrimSpace(command.ExternalID) == "" || strings.TrimSpace(command.Title) == "" {
        return CommentRow{}, http.StatusBadRequest
    }
    command.OpenItem = true
    command.Note = note
    if command.Lane == "" {
        command.Lane = "comment"
    }
    commentRows[command.ExternalID] = command
    return command, http.StatusCreated
}

func registerComment(router *gin.Engine) {
    router.POST("/api/comment", func(c *gin.Context) {
        var command CommentRow
        if err := c.BindJSON(&command); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "json is required"})
            return
        }
        row, status := saveComment(command)
        if status >= 400 {
            c.JSON(status, gin.H{"error": "refused"})
            return
        }
        c.JSON(status, row)
    })
    router.GET("/api/comment", func(c *gin.Context) {
        needle := strings.ToLower(c.Query("q"))
        found := make([]CommentRow, 0)
        for _, row := range commentRows {
            if c.DefaultQuery("open", "true") != "false" && !row.OpenItem {
                continue
            }
            hay := strings.ToLower(row.Title + " " + row.Detail + " " + row.Lane)
            if needle != "" && !strings.Contains(hay, needle) {
                continue
            }
            found = append(found, row)
        }
        c.JSON(http.StatusOK, found)
    })
}

func seedComment() {
    if len(commentRows) > 0 {
        return
    }
    for number := 1; number <= 24; number++ {
        saveComment(CommentRow{
            ExternalID: "comment-oncall-" + strconv.Itoa(number),
            Title:      "thread comment " + strconv.Itoa(number),
            Lane:       "comment",
            Detail:     "Seeded thread comment for oncall.",
            Priority:   1 + (number % 5),
        })
    }
}
