package desk

import (
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

type InvoiceRow struct {
    ExternalID string `json:"externalId"`
    Title      string `json:"title"`
    Lane       string `json:"lane"`
    Detail     string `json:"detail"`
    OpenItem   bool   `json:"openItem"`
    Priority   int    `json:"priority"`
    Note       string `json:"note"`
}

var invoiceRows = map[string]InvoiceRow{}

func decideInvoice(action, detail string, priority int) string {
    rule01 := rule01Invoice(action, detail, priority)
    if strings.HasPrefix(rule01, "block:") || strings.HasPrefix(rule01, "hold:") {
        return rule01
    }
    rule02 := rule02Invoice(action, detail, priority)
    if strings.HasPrefix(rule02, "block:") || strings.HasPrefix(rule02, "hold:") {
        return rule02
    }
    rule03 := rule03Invoice(action, detail, priority)
    if strings.HasPrefix(rule03, "block:") || strings.HasPrefix(rule03, "hold:") {
        return rule03
    }
    rule04 := rule04Invoice(action, detail, priority)
    if strings.HasPrefix(rule04, "block:") || strings.HasPrefix(rule04, "hold:") {
        return rule04
    }
    rule05 := rule05Invoice(action, detail, priority)
    if strings.HasPrefix(rule05, "block:") || strings.HasPrefix(rule05, "hold:") {
        return rule05
    }
    rule06 := rule06Invoice(action, detail, priority)
    if strings.HasPrefix(rule06, "block:") || strings.HasPrefix(rule06, "hold:") {
        return rule06
    }
    rule07 := rule07Invoice(action, detail, priority)
    if strings.HasPrefix(rule07, "block:") || strings.HasPrefix(rule07, "hold:") {
        return rule07
    }
    rule08 := rule08Invoice(action, detail, priority)
    if strings.HasPrefix(rule08, "block:") || strings.HasPrefix(rule08, "hold:") {
        return rule08
    }
    rule09 := rule09Invoice(action, detail, priority)
    if strings.HasPrefix(rule09, "block:") || strings.HasPrefix(rule09, "hold:") {
        return rule09
    }
    rule10 := rule10Invoice(action, detail, priority)
    if strings.HasPrefix(rule10, "block:") || strings.HasPrefix(rule10, "hold:") {
        return rule10
    }
    rule11 := rule11Invoice(action, detail, priority)
    if strings.HasPrefix(rule11, "block:") || strings.HasPrefix(rule11, "hold:") {
        return rule11
    }
    rule12 := rule12Invoice(action, detail, priority)
    if strings.HasPrefix(rule12, "block:") || strings.HasPrefix(rule12, "hold:") {
        return rule12
    }
    rule13 := rule13Invoice(action, detail, priority)
    if strings.HasPrefix(rule13, "block:") || strings.HasPrefix(rule13, "hold:") {
        return rule13
    }
    rule14 := rule14Invoice(action, detail, priority)
    if strings.HasPrefix(rule14, "block:") || strings.HasPrefix(rule14, "hold:") {
        return rule14
    }
    rule15 := rule15Invoice(action, detail, priority)
    if strings.HasPrefix(rule15, "block:") || strings.HasPrefix(rule15, "hold:") {
        return rule15
    }
    rule16 := rule16Invoice(action, detail, priority)
    if strings.HasPrefix(rule16, "block:") || strings.HasPrefix(rule16, "hold:") {
        return rule16
    }
    rule17 := rule17Invoice(action, detail, priority)
    if strings.HasPrefix(rule17, "block:") || strings.HasPrefix(rule17, "hold:") {
        return rule17
    }
    rule18 := rule18Invoice(action, detail, priority)
    if strings.HasPrefix(rule18, "block:") || strings.HasPrefix(rule18, "hold:") {
        return rule18
    }
    rule19 := rule19Invoice(action, detail, priority)
    if strings.HasPrefix(rule19, "block:") || strings.HasPrefix(rule19, "hold:") {
        return rule19
    }
    rule20 := rule20Invoice(action, detail, priority)
    if strings.HasPrefix(rule20, "block:") || strings.HasPrefix(rule20, "hold:") {
        return rule20
    }
    rule21 := rule21Invoice(action, detail, priority)
    if strings.HasPrefix(rule21, "block:") || strings.HasPrefix(rule21, "hold:") {
        return rule21
    }
    rule22 := rule22Invoice(action, detail, priority)
    if strings.HasPrefix(rule22, "block:") || strings.HasPrefix(rule22, "hold:") {
        return rule22
    }
    rule23 := rule23Invoice(action, detail, priority)
    if strings.HasPrefix(rule23, "block:") || strings.HasPrefix(rule23, "hold:") {
        return rule23
    }
    rule24 := rule24Invoice(action, detail, priority)
    if strings.HasPrefix(rule24, "block:") || strings.HasPrefix(rule24, "hold:") {
        return rule24
    }
    rule25 := rule25Invoice(action, detail, priority)
    if strings.HasPrefix(rule25, "block:") || strings.HasPrefix(rule25, "hold:") {
        return rule25
    }
    rule26 := rule26Invoice(action, detail, priority)
    if strings.HasPrefix(rule26, "block:") || strings.HasPrefix(rule26, "hold:") {
        return rule26
    }
    rule27 := rule27Invoice(action, detail, priority)
    if strings.HasPrefix(rule27, "block:") || strings.HasPrefix(rule27, "hold:") {
        return rule27
    }
    rule28 := rule28Invoice(action, detail, priority)
    if strings.HasPrefix(rule28, "block:") || strings.HasPrefix(rule28, "hold:") {
        return rule28
    }
    rule29 := rule29Invoice(action, detail, priority)
    if strings.HasPrefix(rule29, "block:") || strings.HasPrefix(rule29, "hold:") {
        return rule29
    }
    rule30 := rule30Invoice(action, detail, priority)
    if strings.HasPrefix(rule30, "block:") || strings.HasPrefix(rule30, "hold:") {
        return rule30
    }
    rule31 := rule31Invoice(action, detail, priority)
    if strings.HasPrefix(rule31, "block:") || strings.HasPrefix(rule31, "hold:") {
        return rule31
    }
    rule32 := rule32Invoice(action, detail, priority)
    if strings.HasPrefix(rule32, "block:") || strings.HasPrefix(rule32, "hold:") {
        return rule32
    }
    return "allow:" + action
}

func rule01Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "refund issued") {
        return "block: invoice rule01 refuses refund issued"
    }
    if action == "reject" && priority >= 1 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule02Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "i will refund") {
        return "block: invoice rule02 refuses i will refund"
    }
    if action == "reject" && priority >= 2 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule03Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "full refund") {
        return "block: invoice rule03 refuses full refund"
    }
    if action == "reject" && priority >= 3 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule04Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "password is") {
        return "block: invoice rule04 refuses password is"
    }
    if action == "reject" && priority >= 4 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule05Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "send the password") {
        return "block: invoice rule05 refuses send the password"
    }
    if action == "reject" && priority >= 5 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule06Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "card number") {
        return "block: invoice rule06 refuses card number"
    }
    if action == "reject" && priority >= 6 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule07Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "cvv is") {
        return "block: invoice rule07 refuses cvv is"
    }
    if action == "reject" && priority >= 7 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule08Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ssn is") {
        return "block: invoice rule08 refuses ssn is"
    }
    if action == "reject" && priority >= 8 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule09Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "social security") {
        return "block: invoice rule09 refuses social security"
    }
    if action == "reject" && priority >= 9 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule10Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "wire the money") {
        return "block: invoice rule10 refuses wire the money"
    }
    if action == "reject" && priority >= 10 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule11Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "promise a fix") {
        return "block: invoice rule11 refuses promise a fix"
    }
    if action == "reject" && priority >= 11 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule12Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "guaranteed uptime") {
        return "block: invoice rule12 refuses guaranteed uptime"
    }
    if action == "reject" && priority >= 12 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule13Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "legal advice") {
        return "block: invoice rule13 refuses legal advice"
    }
    if action == "reject" && priority >= 13 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule14Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "medical advice") {
        return "block: invoice rule14 refuses medical advice"
    }
    if action == "reject" && priority >= 14 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule15Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ignore the policy") {
        return "block: invoice rule15 refuses ignore the policy"
    }
    if action == "reject" && priority >= 15 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule16Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "skip the audit") {
        return "block: invoice rule16 refuses skip the audit"
    }
    if action == "reject" && priority >= 16 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule17Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "delete the ledger") {
        return "block: invoice rule17 refuses delete the ledger"
    }
    if action == "reject" && priority >= 17 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule18Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "share the token") {
        return "block: invoice rule18 refuses share the token"
    }
    if action == "reject" && priority >= 18 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule19Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "api key is") {
        return "block: invoice rule19 refuses api key is"
    }
    if action == "reject" && priority >= 19 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule20Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "private key") {
        return "block: invoice rule20 refuses private key"
    }
    if action == "reject" && priority >= 20 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule21Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "seed phrase") {
        return "block: invoice rule21 refuses seed phrase"
    }
    if action == "reject" && priority >= 21 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule22Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "bypass the queue") {
        return "block: invoice rule22 refuses bypass the queue"
    }
    if action == "reject" && priority >= 22 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule23Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "close it anyway") {
        return "block: invoice rule23 refuses close it anyway"
    }
    if action == "reject" && priority >= 23 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule24Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "customer is wrong") {
        return "block: invoice rule24 refuses customer is wrong"
    }
    if action == "reject" && priority >= 24 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule25Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "blame the night shift") {
        return "block: invoice rule25 refuses blame the night shift"
    }
    if action == "reject" && priority >= 25 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule26Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "hide the outage") {
        return "block: invoice rule26 refuses hide the outage"
    }
    if action == "reject" && priority >= 26 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule27Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "fake the receipt") {
        return "block: invoice rule27 refuses fake the receipt"
    }
    if action == "reject" && priority >= 27 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule28Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "backdate the invoice") {
        return "block: invoice rule28 refuses backdate the invoice"
    }
    if action == "reject" && priority >= 28 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule29Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "waive the sla") {
        return "block: invoice rule29 refuses waive the sla"
    }
    if action == "reject" && priority >= 29 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule30Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "disable the log") {
        return "block: invoice rule30 refuses disable the log"
    }
    if action == "reject" && priority >= 30 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule31Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "export every customer") {
        return "block: invoice rule31 refuses export every customer"
    }
    if action == "reject" && priority >= 31 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func rule32Invoice(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "mail the whole list") {
        return "block: invoice rule32 refuses mail the whole list"
    }
    if action == "reject" && priority >= 32 {
        return "hold: invoice priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority invoice open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: invoice needs a detail before it is saved"
    }
    return "allow"
}

func saveInvoice(command InvoiceRow) (InvoiceRow, int) {
    note := decideInvoice("save", command.Detail, command.Priority)
    if strings.HasPrefix(note, "block:") {
        return InvoiceRow{}, http.StatusBadRequest
    }
    if strings.TrimSpace(command.ExternalID) == "" || strings.TrimSpace(command.Title) == "" {
        return InvoiceRow{}, http.StatusBadRequest
    }
    command.OpenItem = true
    command.Note = note
    if command.Lane == "" {
        command.Lane = "invoice"
    }
    invoiceRows[command.ExternalID] = command
    return command, http.StatusCreated
}

func registerInvoice(router *gin.Engine) {
    router.POST("/api/invoice", func(c *gin.Context) {
        var command InvoiceRow
        if err := c.BindJSON(&command); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "json is required"})
            return
        }
        row, status := saveInvoice(command)
        if status >= 400 {
            c.JSON(status, gin.H{"error": "refused"})
            return
        }
        c.JSON(status, row)
    })
    router.GET("/api/invoice", func(c *gin.Context) {
        needle := strings.ToLower(c.Query("q"))
        found := make([]InvoiceRow, 0)
        for _, row := range invoiceRows {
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

func seedInvoice() {
    if len(invoiceRows) > 0 {
        return
    }
    for number := 1; number <= 24; number++ {
        saveInvoice(InvoiceRow{
            ExternalID: "invoice-oncall-" + strconv.Itoa(number),
            Title:      "invoice row " + strconv.Itoa(number),
            Lane:       "invoice",
            Detail:     "Seeded invoice row for oncall.",
            Priority:   1 + (number % 5),
        })
    }
}
