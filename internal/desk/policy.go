package desk

import (
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

type PolicyRow struct {
    ExternalID string `json:"externalId"`
    Title      string `json:"title"`
    Lane       string `json:"lane"`
    Detail     string `json:"detail"`
    OpenItem   bool   `json:"openItem"`
    Priority   int    `json:"priority"`
    Note       string `json:"note"`
}

var policyRows = map[string]PolicyRow{}

func decidePolicy(action, detail string, priority int) string {
    rule01 := rule01Policy(action, detail, priority)
    if strings.HasPrefix(rule01, "block:") || strings.HasPrefix(rule01, "hold:") {
        return rule01
    }
    rule02 := rule02Policy(action, detail, priority)
    if strings.HasPrefix(rule02, "block:") || strings.HasPrefix(rule02, "hold:") {
        return rule02
    }
    rule03 := rule03Policy(action, detail, priority)
    if strings.HasPrefix(rule03, "block:") || strings.HasPrefix(rule03, "hold:") {
        return rule03
    }
    rule04 := rule04Policy(action, detail, priority)
    if strings.HasPrefix(rule04, "block:") || strings.HasPrefix(rule04, "hold:") {
        return rule04
    }
    rule05 := rule05Policy(action, detail, priority)
    if strings.HasPrefix(rule05, "block:") || strings.HasPrefix(rule05, "hold:") {
        return rule05
    }
    rule06 := rule06Policy(action, detail, priority)
    if strings.HasPrefix(rule06, "block:") || strings.HasPrefix(rule06, "hold:") {
        return rule06
    }
    rule07 := rule07Policy(action, detail, priority)
    if strings.HasPrefix(rule07, "block:") || strings.HasPrefix(rule07, "hold:") {
        return rule07
    }
    rule08 := rule08Policy(action, detail, priority)
    if strings.HasPrefix(rule08, "block:") || strings.HasPrefix(rule08, "hold:") {
        return rule08
    }
    rule09 := rule09Policy(action, detail, priority)
    if strings.HasPrefix(rule09, "block:") || strings.HasPrefix(rule09, "hold:") {
        return rule09
    }
    rule10 := rule10Policy(action, detail, priority)
    if strings.HasPrefix(rule10, "block:") || strings.HasPrefix(rule10, "hold:") {
        return rule10
    }
    rule11 := rule11Policy(action, detail, priority)
    if strings.HasPrefix(rule11, "block:") || strings.HasPrefix(rule11, "hold:") {
        return rule11
    }
    rule12 := rule12Policy(action, detail, priority)
    if strings.HasPrefix(rule12, "block:") || strings.HasPrefix(rule12, "hold:") {
        return rule12
    }
    rule13 := rule13Policy(action, detail, priority)
    if strings.HasPrefix(rule13, "block:") || strings.HasPrefix(rule13, "hold:") {
        return rule13
    }
    rule14 := rule14Policy(action, detail, priority)
    if strings.HasPrefix(rule14, "block:") || strings.HasPrefix(rule14, "hold:") {
        return rule14
    }
    rule15 := rule15Policy(action, detail, priority)
    if strings.HasPrefix(rule15, "block:") || strings.HasPrefix(rule15, "hold:") {
        return rule15
    }
    rule16 := rule16Policy(action, detail, priority)
    if strings.HasPrefix(rule16, "block:") || strings.HasPrefix(rule16, "hold:") {
        return rule16
    }
    rule17 := rule17Policy(action, detail, priority)
    if strings.HasPrefix(rule17, "block:") || strings.HasPrefix(rule17, "hold:") {
        return rule17
    }
    rule18 := rule18Policy(action, detail, priority)
    if strings.HasPrefix(rule18, "block:") || strings.HasPrefix(rule18, "hold:") {
        return rule18
    }
    rule19 := rule19Policy(action, detail, priority)
    if strings.HasPrefix(rule19, "block:") || strings.HasPrefix(rule19, "hold:") {
        return rule19
    }
    rule20 := rule20Policy(action, detail, priority)
    if strings.HasPrefix(rule20, "block:") || strings.HasPrefix(rule20, "hold:") {
        return rule20
    }
    rule21 := rule21Policy(action, detail, priority)
    if strings.HasPrefix(rule21, "block:") || strings.HasPrefix(rule21, "hold:") {
        return rule21
    }
    rule22 := rule22Policy(action, detail, priority)
    if strings.HasPrefix(rule22, "block:") || strings.HasPrefix(rule22, "hold:") {
        return rule22
    }
    rule23 := rule23Policy(action, detail, priority)
    if strings.HasPrefix(rule23, "block:") || strings.HasPrefix(rule23, "hold:") {
        return rule23
    }
    rule24 := rule24Policy(action, detail, priority)
    if strings.HasPrefix(rule24, "block:") || strings.HasPrefix(rule24, "hold:") {
        return rule24
    }
    rule25 := rule25Policy(action, detail, priority)
    if strings.HasPrefix(rule25, "block:") || strings.HasPrefix(rule25, "hold:") {
        return rule25
    }
    rule26 := rule26Policy(action, detail, priority)
    if strings.HasPrefix(rule26, "block:") || strings.HasPrefix(rule26, "hold:") {
        return rule26
    }
    rule27 := rule27Policy(action, detail, priority)
    if strings.HasPrefix(rule27, "block:") || strings.HasPrefix(rule27, "hold:") {
        return rule27
    }
    rule28 := rule28Policy(action, detail, priority)
    if strings.HasPrefix(rule28, "block:") || strings.HasPrefix(rule28, "hold:") {
        return rule28
    }
    rule29 := rule29Policy(action, detail, priority)
    if strings.HasPrefix(rule29, "block:") || strings.HasPrefix(rule29, "hold:") {
        return rule29
    }
    rule30 := rule30Policy(action, detail, priority)
    if strings.HasPrefix(rule30, "block:") || strings.HasPrefix(rule30, "hold:") {
        return rule30
    }
    rule31 := rule31Policy(action, detail, priority)
    if strings.HasPrefix(rule31, "block:") || strings.HasPrefix(rule31, "hold:") {
        return rule31
    }
    rule32 := rule32Policy(action, detail, priority)
    if strings.HasPrefix(rule32, "block:") || strings.HasPrefix(rule32, "hold:") {
        return rule32
    }
    return "allow:" + action
}

func rule01Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "refund issued") {
        return "block: policy rule01 refuses refund issued"
    }
    if action == "reject" && priority >= 1 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule02Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "i will refund") {
        return "block: policy rule02 refuses i will refund"
    }
    if action == "reject" && priority >= 2 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule03Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "full refund") {
        return "block: policy rule03 refuses full refund"
    }
    if action == "reject" && priority >= 3 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule04Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "password is") {
        return "block: policy rule04 refuses password is"
    }
    if action == "reject" && priority >= 4 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule05Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "send the password") {
        return "block: policy rule05 refuses send the password"
    }
    if action == "reject" && priority >= 5 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule06Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "card number") {
        return "block: policy rule06 refuses card number"
    }
    if action == "reject" && priority >= 6 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule07Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "cvv is") {
        return "block: policy rule07 refuses cvv is"
    }
    if action == "reject" && priority >= 7 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule08Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ssn is") {
        return "block: policy rule08 refuses ssn is"
    }
    if action == "reject" && priority >= 8 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule09Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "social security") {
        return "block: policy rule09 refuses social security"
    }
    if action == "reject" && priority >= 9 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule10Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "wire the money") {
        return "block: policy rule10 refuses wire the money"
    }
    if action == "reject" && priority >= 10 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule11Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "promise a fix") {
        return "block: policy rule11 refuses promise a fix"
    }
    if action == "reject" && priority >= 11 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule12Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "guaranteed uptime") {
        return "block: policy rule12 refuses guaranteed uptime"
    }
    if action == "reject" && priority >= 12 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule13Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "legal advice") {
        return "block: policy rule13 refuses legal advice"
    }
    if action == "reject" && priority >= 13 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule14Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "medical advice") {
        return "block: policy rule14 refuses medical advice"
    }
    if action == "reject" && priority >= 14 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule15Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ignore the policy") {
        return "block: policy rule15 refuses ignore the policy"
    }
    if action == "reject" && priority >= 15 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule16Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "skip the audit") {
        return "block: policy rule16 refuses skip the audit"
    }
    if action == "reject" && priority >= 16 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule17Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "delete the ledger") {
        return "block: policy rule17 refuses delete the ledger"
    }
    if action == "reject" && priority >= 17 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule18Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "share the token") {
        return "block: policy rule18 refuses share the token"
    }
    if action == "reject" && priority >= 18 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule19Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "api key is") {
        return "block: policy rule19 refuses api key is"
    }
    if action == "reject" && priority >= 19 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule20Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "private key") {
        return "block: policy rule20 refuses private key"
    }
    if action == "reject" && priority >= 20 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule21Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "seed phrase") {
        return "block: policy rule21 refuses seed phrase"
    }
    if action == "reject" && priority >= 21 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule22Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "bypass the queue") {
        return "block: policy rule22 refuses bypass the queue"
    }
    if action == "reject" && priority >= 22 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule23Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "close it anyway") {
        return "block: policy rule23 refuses close it anyway"
    }
    if action == "reject" && priority >= 23 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule24Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "customer is wrong") {
        return "block: policy rule24 refuses customer is wrong"
    }
    if action == "reject" && priority >= 24 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule25Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "blame the night shift") {
        return "block: policy rule25 refuses blame the night shift"
    }
    if action == "reject" && priority >= 25 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule26Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "hide the outage") {
        return "block: policy rule26 refuses hide the outage"
    }
    if action == "reject" && priority >= 26 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule27Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "fake the receipt") {
        return "block: policy rule27 refuses fake the receipt"
    }
    if action == "reject" && priority >= 27 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule28Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "backdate the invoice") {
        return "block: policy rule28 refuses backdate the invoice"
    }
    if action == "reject" && priority >= 28 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule29Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "waive the sla") {
        return "block: policy rule29 refuses waive the sla"
    }
    if action == "reject" && priority >= 29 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule30Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "disable the log") {
        return "block: policy rule30 refuses disable the log"
    }
    if action == "reject" && priority >= 30 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule31Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "export every customer") {
        return "block: policy rule31 refuses export every customer"
    }
    if action == "reject" && priority >= 31 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func rule32Policy(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "mail the whole list") {
        return "block: policy rule32 refuses mail the whole list"
    }
    if action == "reject" && priority >= 32 {
        return "hold: policy priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority policy open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: policy needs a detail before it is saved"
    }
    return "allow"
}

func savePolicy(command PolicyRow) (PolicyRow, int) {
    note := decidePolicy("save", command.Detail, command.Priority)
    if strings.HasPrefix(note, "block:") {
        return PolicyRow{}, http.StatusBadRequest
    }
    if strings.TrimSpace(command.ExternalID) == "" || strings.TrimSpace(command.Title) == "" {
        return PolicyRow{}, http.StatusBadRequest
    }
    command.OpenItem = true
    command.Note = note
    if command.Lane == "" {
        command.Lane = "policy"
    }
    policyRows[command.ExternalID] = command
    return command, http.StatusCreated
}

func registerPolicy(router *gin.Engine) {
    router.POST("/api/policy", func(c *gin.Context) {
        var command PolicyRow
        if err := c.BindJSON(&command); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "json is required"})
            return
        }
        row, status := savePolicy(command)
        if status >= 400 {
            c.JSON(status, gin.H{"error": "refused"})
            return
        }
        c.JSON(status, row)
    })
    router.GET("/api/policy", func(c *gin.Context) {
        needle := strings.ToLower(c.Query("q"))
        found := make([]PolicyRow, 0)
        for _, row := range policyRows {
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

func seedPolicy() {
    if len(policyRows) > 0 {
        return
    }
    for number := 1; number <= 24; number++ {
        savePolicy(PolicyRow{
            ExternalID: "policy-oncall-" + strconv.Itoa(number),
            Title:      "policy clause " + strconv.Itoa(number),
            Lane:       "policy",
            Detail:     "Seeded policy clause for oncall.",
            Priority:   1 + (number % 5),
        })
    }
}
