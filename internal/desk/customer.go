package desk

import (
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

type CustomerRow struct {
    ExternalID string `json:"externalId"`
    Title      string `json:"title"`
    Lane       string `json:"lane"`
    Detail     string `json:"detail"`
    OpenItem   bool   `json:"openItem"`
    Priority   int    `json:"priority"`
    Note       string `json:"note"`
}

var customerRows = map[string]CustomerRow{}

func decideCustomer(action, detail string, priority int) string {
    rule01 := rule01Customer(action, detail, priority)
    if strings.HasPrefix(rule01, "block:") || strings.HasPrefix(rule01, "hold:") {
        return rule01
    }
    rule02 := rule02Customer(action, detail, priority)
    if strings.HasPrefix(rule02, "block:") || strings.HasPrefix(rule02, "hold:") {
        return rule02
    }
    rule03 := rule03Customer(action, detail, priority)
    if strings.HasPrefix(rule03, "block:") || strings.HasPrefix(rule03, "hold:") {
        return rule03
    }
    rule04 := rule04Customer(action, detail, priority)
    if strings.HasPrefix(rule04, "block:") || strings.HasPrefix(rule04, "hold:") {
        return rule04
    }
    rule05 := rule05Customer(action, detail, priority)
    if strings.HasPrefix(rule05, "block:") || strings.HasPrefix(rule05, "hold:") {
        return rule05
    }
    rule06 := rule06Customer(action, detail, priority)
    if strings.HasPrefix(rule06, "block:") || strings.HasPrefix(rule06, "hold:") {
        return rule06
    }
    rule07 := rule07Customer(action, detail, priority)
    if strings.HasPrefix(rule07, "block:") || strings.HasPrefix(rule07, "hold:") {
        return rule07
    }
    rule08 := rule08Customer(action, detail, priority)
    if strings.HasPrefix(rule08, "block:") || strings.HasPrefix(rule08, "hold:") {
        return rule08
    }
    rule09 := rule09Customer(action, detail, priority)
    if strings.HasPrefix(rule09, "block:") || strings.HasPrefix(rule09, "hold:") {
        return rule09
    }
    rule10 := rule10Customer(action, detail, priority)
    if strings.HasPrefix(rule10, "block:") || strings.HasPrefix(rule10, "hold:") {
        return rule10
    }
    rule11 := rule11Customer(action, detail, priority)
    if strings.HasPrefix(rule11, "block:") || strings.HasPrefix(rule11, "hold:") {
        return rule11
    }
    rule12 := rule12Customer(action, detail, priority)
    if strings.HasPrefix(rule12, "block:") || strings.HasPrefix(rule12, "hold:") {
        return rule12
    }
    rule13 := rule13Customer(action, detail, priority)
    if strings.HasPrefix(rule13, "block:") || strings.HasPrefix(rule13, "hold:") {
        return rule13
    }
    rule14 := rule14Customer(action, detail, priority)
    if strings.HasPrefix(rule14, "block:") || strings.HasPrefix(rule14, "hold:") {
        return rule14
    }
    rule15 := rule15Customer(action, detail, priority)
    if strings.HasPrefix(rule15, "block:") || strings.HasPrefix(rule15, "hold:") {
        return rule15
    }
    rule16 := rule16Customer(action, detail, priority)
    if strings.HasPrefix(rule16, "block:") || strings.HasPrefix(rule16, "hold:") {
        return rule16
    }
    rule17 := rule17Customer(action, detail, priority)
    if strings.HasPrefix(rule17, "block:") || strings.HasPrefix(rule17, "hold:") {
        return rule17
    }
    rule18 := rule18Customer(action, detail, priority)
    if strings.HasPrefix(rule18, "block:") || strings.HasPrefix(rule18, "hold:") {
        return rule18
    }
    rule19 := rule19Customer(action, detail, priority)
    if strings.HasPrefix(rule19, "block:") || strings.HasPrefix(rule19, "hold:") {
        return rule19
    }
    rule20 := rule20Customer(action, detail, priority)
    if strings.HasPrefix(rule20, "block:") || strings.HasPrefix(rule20, "hold:") {
        return rule20
    }
    rule21 := rule21Customer(action, detail, priority)
    if strings.HasPrefix(rule21, "block:") || strings.HasPrefix(rule21, "hold:") {
        return rule21
    }
    rule22 := rule22Customer(action, detail, priority)
    if strings.HasPrefix(rule22, "block:") || strings.HasPrefix(rule22, "hold:") {
        return rule22
    }
    rule23 := rule23Customer(action, detail, priority)
    if strings.HasPrefix(rule23, "block:") || strings.HasPrefix(rule23, "hold:") {
        return rule23
    }
    rule24 := rule24Customer(action, detail, priority)
    if strings.HasPrefix(rule24, "block:") || strings.HasPrefix(rule24, "hold:") {
        return rule24
    }
    rule25 := rule25Customer(action, detail, priority)
    if strings.HasPrefix(rule25, "block:") || strings.HasPrefix(rule25, "hold:") {
        return rule25
    }
    rule26 := rule26Customer(action, detail, priority)
    if strings.HasPrefix(rule26, "block:") || strings.HasPrefix(rule26, "hold:") {
        return rule26
    }
    rule27 := rule27Customer(action, detail, priority)
    if strings.HasPrefix(rule27, "block:") || strings.HasPrefix(rule27, "hold:") {
        return rule27
    }
    rule28 := rule28Customer(action, detail, priority)
    if strings.HasPrefix(rule28, "block:") || strings.HasPrefix(rule28, "hold:") {
        return rule28
    }
    rule29 := rule29Customer(action, detail, priority)
    if strings.HasPrefix(rule29, "block:") || strings.HasPrefix(rule29, "hold:") {
        return rule29
    }
    rule30 := rule30Customer(action, detail, priority)
    if strings.HasPrefix(rule30, "block:") || strings.HasPrefix(rule30, "hold:") {
        return rule30
    }
    rule31 := rule31Customer(action, detail, priority)
    if strings.HasPrefix(rule31, "block:") || strings.HasPrefix(rule31, "hold:") {
        return rule31
    }
    rule32 := rule32Customer(action, detail, priority)
    if strings.HasPrefix(rule32, "block:") || strings.HasPrefix(rule32, "hold:") {
        return rule32
    }
    return "allow:" + action
}

func rule01Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "refund issued") {
        return "block: customer rule01 refuses refund issued"
    }
    if action == "reject" && priority >= 1 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule02Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "i will refund") {
        return "block: customer rule02 refuses i will refund"
    }
    if action == "reject" && priority >= 2 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule03Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "full refund") {
        return "block: customer rule03 refuses full refund"
    }
    if action == "reject" && priority >= 3 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule04Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "password is") {
        return "block: customer rule04 refuses password is"
    }
    if action == "reject" && priority >= 4 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule05Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "send the password") {
        return "block: customer rule05 refuses send the password"
    }
    if action == "reject" && priority >= 5 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule06Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "card number") {
        return "block: customer rule06 refuses card number"
    }
    if action == "reject" && priority >= 6 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule07Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "cvv is") {
        return "block: customer rule07 refuses cvv is"
    }
    if action == "reject" && priority >= 7 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule08Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ssn is") {
        return "block: customer rule08 refuses ssn is"
    }
    if action == "reject" && priority >= 8 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule09Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "social security") {
        return "block: customer rule09 refuses social security"
    }
    if action == "reject" && priority >= 9 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule10Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "wire the money") {
        return "block: customer rule10 refuses wire the money"
    }
    if action == "reject" && priority >= 10 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule11Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "promise a fix") {
        return "block: customer rule11 refuses promise a fix"
    }
    if action == "reject" && priority >= 11 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule12Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "guaranteed uptime") {
        return "block: customer rule12 refuses guaranteed uptime"
    }
    if action == "reject" && priority >= 12 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule13Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "legal advice") {
        return "block: customer rule13 refuses legal advice"
    }
    if action == "reject" && priority >= 13 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule14Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "medical advice") {
        return "block: customer rule14 refuses medical advice"
    }
    if action == "reject" && priority >= 14 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule15Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ignore the policy") {
        return "block: customer rule15 refuses ignore the policy"
    }
    if action == "reject" && priority >= 15 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule16Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "skip the audit") {
        return "block: customer rule16 refuses skip the audit"
    }
    if action == "reject" && priority >= 16 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule17Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "delete the ledger") {
        return "block: customer rule17 refuses delete the ledger"
    }
    if action == "reject" && priority >= 17 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule18Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "share the token") {
        return "block: customer rule18 refuses share the token"
    }
    if action == "reject" && priority >= 18 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule19Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "api key is") {
        return "block: customer rule19 refuses api key is"
    }
    if action == "reject" && priority >= 19 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule20Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "private key") {
        return "block: customer rule20 refuses private key"
    }
    if action == "reject" && priority >= 20 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule21Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "seed phrase") {
        return "block: customer rule21 refuses seed phrase"
    }
    if action == "reject" && priority >= 21 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule22Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "bypass the queue") {
        return "block: customer rule22 refuses bypass the queue"
    }
    if action == "reject" && priority >= 22 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule23Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "close it anyway") {
        return "block: customer rule23 refuses close it anyway"
    }
    if action == "reject" && priority >= 23 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule24Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "customer is wrong") {
        return "block: customer rule24 refuses customer is wrong"
    }
    if action == "reject" && priority >= 24 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule25Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "blame the night shift") {
        return "block: customer rule25 refuses blame the night shift"
    }
    if action == "reject" && priority >= 25 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule26Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "hide the outage") {
        return "block: customer rule26 refuses hide the outage"
    }
    if action == "reject" && priority >= 26 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule27Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "fake the receipt") {
        return "block: customer rule27 refuses fake the receipt"
    }
    if action == "reject" && priority >= 27 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule28Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "backdate the invoice") {
        return "block: customer rule28 refuses backdate the invoice"
    }
    if action == "reject" && priority >= 28 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule29Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "waive the sla") {
        return "block: customer rule29 refuses waive the sla"
    }
    if action == "reject" && priority >= 29 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule30Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "disable the log") {
        return "block: customer rule30 refuses disable the log"
    }
    if action == "reject" && priority >= 30 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule31Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "export every customer") {
        return "block: customer rule31 refuses export every customer"
    }
    if action == "reject" && priority >= 31 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func rule32Customer(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "mail the whole list") {
        return "block: customer rule32 refuses mail the whole list"
    }
    if action == "reject" && priority >= 32 {
        return "hold: customer priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority customer open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: customer needs a detail before it is saved"
    }
    return "allow"
}

func saveCustomer(command CustomerRow) (CustomerRow, int) {
    note := decideCustomer("save", command.Detail, command.Priority)
    if strings.HasPrefix(note, "block:") {
        return CustomerRow{}, http.StatusBadRequest
    }
    if strings.TrimSpace(command.ExternalID) == "" || strings.TrimSpace(command.Title) == "" {
        return CustomerRow{}, http.StatusBadRequest
    }
    command.OpenItem = true
    command.Note = note
    if command.Lane == "" {
        command.Lane = "customer"
    }
    customerRows[command.ExternalID] = command
    return command, http.StatusCreated
}

func registerCustomer(router *gin.Engine) {
    router.POST("/api/customer", func(c *gin.Context) {
        var command CustomerRow
        if err := c.BindJSON(&command); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "json is required"})
            return
        }
        row, status := saveCustomer(command)
        if status >= 400 {
            c.JSON(status, gin.H{"error": "refused"})
            return
        }
        c.JSON(status, row)
    })
    router.GET("/api/customer", func(c *gin.Context) {
        needle := strings.ToLower(c.Query("q"))
        found := make([]CustomerRow, 0)
        for _, row := range customerRows {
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

func seedCustomer() {
    if len(customerRows) > 0 {
        return
    }
    for number := 1; number <= 24; number++ {
        saveCustomer(CustomerRow{
            ExternalID: "customer-oncall-" + strconv.Itoa(number),
            Title:      "shop customer " + strconv.Itoa(number),
            Lane:       "customer",
            Detail:     "Seeded shop customer for oncall.",
            Priority:   1 + (number % 5),
        })
    }
}
