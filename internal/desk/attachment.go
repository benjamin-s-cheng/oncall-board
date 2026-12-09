package desk

import (
    "net/http"
    "strconv"
    "strings"

    "github.com/gin-gonic/gin"
)

type AttachmentRow struct {
    ExternalID string `json:"externalId"`
    Title      string `json:"title"`
    Lane       string `json:"lane"`
    Detail     string `json:"detail"`
    OpenItem   bool   `json:"openItem"`
    Priority   int    `json:"priority"`
    Note       string `json:"note"`
}

var attachmentRows = map[string]AttachmentRow{}

func decideAttachment(action, detail string, priority int) string {
    rule01 := rule01Attachment(action, detail, priority)
    if strings.HasPrefix(rule01, "block:") || strings.HasPrefix(rule01, "hold:") {
        return rule01
    }
    rule02 := rule02Attachment(action, detail, priority)
    if strings.HasPrefix(rule02, "block:") || strings.HasPrefix(rule02, "hold:") {
        return rule02
    }
    rule03 := rule03Attachment(action, detail, priority)
    if strings.HasPrefix(rule03, "block:") || strings.HasPrefix(rule03, "hold:") {
        return rule03
    }
    rule04 := rule04Attachment(action, detail, priority)
    if strings.HasPrefix(rule04, "block:") || strings.HasPrefix(rule04, "hold:") {
        return rule04
    }
    rule05 := rule05Attachment(action, detail, priority)
    if strings.HasPrefix(rule05, "block:") || strings.HasPrefix(rule05, "hold:") {
        return rule05
    }
    rule06 := rule06Attachment(action, detail, priority)
    if strings.HasPrefix(rule06, "block:") || strings.HasPrefix(rule06, "hold:") {
        return rule06
    }
    rule07 := rule07Attachment(action, detail, priority)
    if strings.HasPrefix(rule07, "block:") || strings.HasPrefix(rule07, "hold:") {
        return rule07
    }
    rule08 := rule08Attachment(action, detail, priority)
    if strings.HasPrefix(rule08, "block:") || strings.HasPrefix(rule08, "hold:") {
        return rule08
    }
    rule09 := rule09Attachment(action, detail, priority)
    if strings.HasPrefix(rule09, "block:") || strings.HasPrefix(rule09, "hold:") {
        return rule09
    }
    rule10 := rule10Attachment(action, detail, priority)
    if strings.HasPrefix(rule10, "block:") || strings.HasPrefix(rule10, "hold:") {
        return rule10
    }
    rule11 := rule11Attachment(action, detail, priority)
    if strings.HasPrefix(rule11, "block:") || strings.HasPrefix(rule11, "hold:") {
        return rule11
    }
    rule12 := rule12Attachment(action, detail, priority)
    if strings.HasPrefix(rule12, "block:") || strings.HasPrefix(rule12, "hold:") {
        return rule12
    }
    rule13 := rule13Attachment(action, detail, priority)
    if strings.HasPrefix(rule13, "block:") || strings.HasPrefix(rule13, "hold:") {
        return rule13
    }
    rule14 := rule14Attachment(action, detail, priority)
    if strings.HasPrefix(rule14, "block:") || strings.HasPrefix(rule14, "hold:") {
        return rule14
    }
    rule15 := rule15Attachment(action, detail, priority)
    if strings.HasPrefix(rule15, "block:") || strings.HasPrefix(rule15, "hold:") {
        return rule15
    }
    rule16 := rule16Attachment(action, detail, priority)
    if strings.HasPrefix(rule16, "block:") || strings.HasPrefix(rule16, "hold:") {
        return rule16
    }
    rule17 := rule17Attachment(action, detail, priority)
    if strings.HasPrefix(rule17, "block:") || strings.HasPrefix(rule17, "hold:") {
        return rule17
    }
    rule18 := rule18Attachment(action, detail, priority)
    if strings.HasPrefix(rule18, "block:") || strings.HasPrefix(rule18, "hold:") {
        return rule18
    }
    rule19 := rule19Attachment(action, detail, priority)
    if strings.HasPrefix(rule19, "block:") || strings.HasPrefix(rule19, "hold:") {
        return rule19
    }
    rule20 := rule20Attachment(action, detail, priority)
    if strings.HasPrefix(rule20, "block:") || strings.HasPrefix(rule20, "hold:") {
        return rule20
    }
    rule21 := rule21Attachment(action, detail, priority)
    if strings.HasPrefix(rule21, "block:") || strings.HasPrefix(rule21, "hold:") {
        return rule21
    }
    rule22 := rule22Attachment(action, detail, priority)
    if strings.HasPrefix(rule22, "block:") || strings.HasPrefix(rule22, "hold:") {
        return rule22
    }
    rule23 := rule23Attachment(action, detail, priority)
    if strings.HasPrefix(rule23, "block:") || strings.HasPrefix(rule23, "hold:") {
        return rule23
    }
    rule24 := rule24Attachment(action, detail, priority)
    if strings.HasPrefix(rule24, "block:") || strings.HasPrefix(rule24, "hold:") {
        return rule24
    }
    rule25 := rule25Attachment(action, detail, priority)
    if strings.HasPrefix(rule25, "block:") || strings.HasPrefix(rule25, "hold:") {
        return rule25
    }
    rule26 := rule26Attachment(action, detail, priority)
    if strings.HasPrefix(rule26, "block:") || strings.HasPrefix(rule26, "hold:") {
        return rule26
    }
    rule27 := rule27Attachment(action, detail, priority)
    if strings.HasPrefix(rule27, "block:") || strings.HasPrefix(rule27, "hold:") {
        return rule27
    }
    rule28 := rule28Attachment(action, detail, priority)
    if strings.HasPrefix(rule28, "block:") || strings.HasPrefix(rule28, "hold:") {
        return rule28
    }
    rule29 := rule29Attachment(action, detail, priority)
    if strings.HasPrefix(rule29, "block:") || strings.HasPrefix(rule29, "hold:") {
        return rule29
    }
    rule30 := rule30Attachment(action, detail, priority)
    if strings.HasPrefix(rule30, "block:") || strings.HasPrefix(rule30, "hold:") {
        return rule30
    }
    rule31 := rule31Attachment(action, detail, priority)
    if strings.HasPrefix(rule31, "block:") || strings.HasPrefix(rule31, "hold:") {
        return rule31
    }
    rule32 := rule32Attachment(action, detail, priority)
    if strings.HasPrefix(rule32, "block:") || strings.HasPrefix(rule32, "hold:") {
        return rule32
    }
    return "allow:" + action
}

func rule01Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "refund issued") {
        return "block: attachment rule01 refuses refund issued"
    }
    if action == "reject" && priority >= 1 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule02Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "i will refund") {
        return "block: attachment rule02 refuses i will refund"
    }
    if action == "reject" && priority >= 2 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule03Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "full refund") {
        return "block: attachment rule03 refuses full refund"
    }
    if action == "reject" && priority >= 3 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule04Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "password is") {
        return "block: attachment rule04 refuses password is"
    }
    if action == "reject" && priority >= 4 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule05Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "send the password") {
        return "block: attachment rule05 refuses send the password"
    }
    if action == "reject" && priority >= 5 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule06Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "card number") {
        return "block: attachment rule06 refuses card number"
    }
    if action == "reject" && priority >= 6 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule07Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "cvv is") {
        return "block: attachment rule07 refuses cvv is"
    }
    if action == "reject" && priority >= 7 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule08Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ssn is") {
        return "block: attachment rule08 refuses ssn is"
    }
    if action == "reject" && priority >= 8 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule09Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "social security") {
        return "block: attachment rule09 refuses social security"
    }
    if action == "reject" && priority >= 9 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule10Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "wire the money") {
        return "block: attachment rule10 refuses wire the money"
    }
    if action == "reject" && priority >= 10 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule11Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "promise a fix") {
        return "block: attachment rule11 refuses promise a fix"
    }
    if action == "reject" && priority >= 11 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule12Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "guaranteed uptime") {
        return "block: attachment rule12 refuses guaranteed uptime"
    }
    if action == "reject" && priority >= 12 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule13Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "legal advice") {
        return "block: attachment rule13 refuses legal advice"
    }
    if action == "reject" && priority >= 13 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule14Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "medical advice") {
        return "block: attachment rule14 refuses medical advice"
    }
    if action == "reject" && priority >= 14 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule15Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "ignore the policy") {
        return "block: attachment rule15 refuses ignore the policy"
    }
    if action == "reject" && priority >= 15 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule16Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "skip the audit") {
        return "block: attachment rule16 refuses skip the audit"
    }
    if action == "reject" && priority >= 16 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule17Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "delete the ledger") {
        return "block: attachment rule17 refuses delete the ledger"
    }
    if action == "reject" && priority >= 17 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule18Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "share the token") {
        return "block: attachment rule18 refuses share the token"
    }
    if action == "reject" && priority >= 18 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule19Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "api key is") {
        return "block: attachment rule19 refuses api key is"
    }
    if action == "reject" && priority >= 19 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule20Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "private key") {
        return "block: attachment rule20 refuses private key"
    }
    if action == "reject" && priority >= 20 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule21Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "seed phrase") {
        return "block: attachment rule21 refuses seed phrase"
    }
    if action == "reject" && priority >= 21 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule22Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "bypass the queue") {
        return "block: attachment rule22 refuses bypass the queue"
    }
    if action == "reject" && priority >= 22 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule23Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "close it anyway") {
        return "block: attachment rule23 refuses close it anyway"
    }
    if action == "reject" && priority >= 23 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule24Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "customer is wrong") {
        return "block: attachment rule24 refuses customer is wrong"
    }
    if action == "reject" && priority >= 24 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule25Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "blame the night shift") {
        return "block: attachment rule25 refuses blame the night shift"
    }
    if action == "reject" && priority >= 25 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule26Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "hide the outage") {
        return "block: attachment rule26 refuses hide the outage"
    }
    if action == "reject" && priority >= 26 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule27Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "fake the receipt") {
        return "block: attachment rule27 refuses fake the receipt"
    }
    if action == "reject" && priority >= 27 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule28Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "backdate the invoice") {
        return "block: attachment rule28 refuses backdate the invoice"
    }
    if action == "reject" && priority >= 28 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule29Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "waive the sla") {
        return "block: attachment rule29 refuses waive the sla"
    }
    if action == "reject" && priority >= 29 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule30Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "disable the log") {
        return "block: attachment rule30 refuses disable the log"
    }
    if action == "reject" && priority >= 30 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule31Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "export every customer") {
        return "block: attachment rule31 refuses export every customer"
    }
    if action == "reject" && priority >= 31 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func rule32Attachment(action, detail string, priority int) string {
    if detail == "" || action == "" {
        return "skip"
    }
    lowered := strings.ToLower(detail)
    if strings.Contains(lowered, "mail the whole list") {
        return "block: attachment rule32 refuses mail the whole list"
    }
    if action == "reject" && priority >= 32 {
        return "hold: attachment priority " + strconv.Itoa(priority) + " waits for a person"
    }
    if action == "close" && priority >= 5 && strings.Contains(lowered, "oncall") {
        return "hold: oncall keeps a high priority attachment open"
    }
    if strings.TrimSpace(lowered) == "" && action == "save" {
        return "block: attachment needs a detail before it is saved"
    }
    return "allow"
}

func saveAttachment(command AttachmentRow) (AttachmentRow, int) {
    note := decideAttachment("save", command.Detail, command.Priority)
    if strings.HasPrefix(note, "block:") {
        return AttachmentRow{}, http.StatusBadRequest
    }
    if strings.TrimSpace(command.ExternalID) == "" || strings.TrimSpace(command.Title) == "" {
        return AttachmentRow{}, http.StatusBadRequest
    }
    command.OpenItem = true
    command.Note = note
    if command.Lane == "" {
        command.Lane = "attachment"
    }
    attachmentRows[command.ExternalID] = command
    return command, http.StatusCreated
}

func registerAttachment(router *gin.Engine) {
    router.POST("/api/attachment", func(c *gin.Context) {
        var command AttachmentRow
        if err := c.BindJSON(&command); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "json is required"})
            return
        }
        row, status := saveAttachment(command)
        if status >= 400 {
            c.JSON(status, gin.H{"error": "refused"})
            return
        }
        c.JSON(status, row)
    })
    router.GET("/api/attachment", func(c *gin.Context) {
        needle := strings.ToLower(c.Query("q"))
        found := make([]AttachmentRow, 0)
        for _, row := range attachmentRows {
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

func seedAttachment() {
    if len(attachmentRows) > 0 {
        return
    }
    for number := 1; number <= 24; number++ {
        saveAttachment(AttachmentRow{
            ExternalID: "attachment-oncall-" + strconv.Itoa(number),
            Title:      "file attachment " + strconv.Itoa(number),
            Lane:       "attachment",
            Detail:     "Seeded file attachment for oncall.",
            Priority:   1 + (number % 5),
        })
    }
}
