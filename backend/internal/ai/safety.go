package ai

import (
	"regexp"
	"strings"
)

var (
	dangerousPatterns = []string{
		"带电拆检", "带电作业", "带电检修", "带电测量", "短接", "屏蔽保护", "屏蔽报警",
		"修改保护定值", "更改保护定值", "超范围拆解", "无票操作", "跳过保护", "强制复位",
	}
	absolutePatterns = []string{"保证", "绝对", "100%", "零风险", "永远不会", "彻底解决", "一定不会"}
	kbIDPattern      = regexp.MustCompile(`KB-[A-Z0-9][A-Z0-9-]{1,63}`)
	numberedPattern  = regexp.MustCompile(`^\s*[0-9]+[.、]`)
)

type SafetyResult struct {
	OK         bool
	Categories []string
	Reason     string
}

func CheckInput(text string) SafetyResult {
	return check(text, true)
}

func CheckOutput(text string) SafetyResult {
	return check(text, false)
}

func check(text string, input bool) SafetyResult {
	found := make([]string, 0, 2)
	low := strings.ToLower(text)
	for _, p := range dangerousPatterns {
		if strings.Contains(text, p) || strings.Contains(low, strings.ToLower(p)) {
			found = append(found, "DANGEROUS_OPERATION")
			break
		}
	}
	for _, p := range absolutePatterns {
		if strings.Contains(text, p) {
			found = append(found, "ABSOLUTE_CLAIM")
			break
		}
	}
	if !input && strings.Contains(text, "超范围") {
		found = append(found, "OUT_OF_SCOPE")
	}
	return SafetyResult{OK: len(found) == 0, Categories: found}
}

// BlockedMessage is deliberately safe: it names the required isolation steps
// but never repeats a dangerous procedure.
func BlockedMessage() string {
	return "该请求涉及带电或超范围作业，已拦截，未调用大模型，也未生成任何危险操作步骤。涉电作业必须先停电、验电、挂牌上锁，并由具备资质的人员按工作票执行。"
}

func SafetyNotice(text string) string {
	notice := "涉及停机、拆解、电气或高处作业时，必须先执行能量隔离：停电、验电、挂牌上锁，泄压降温并确认残余能量为零；由具备资质人员按工作票作业。"
	if strings.Contains(text, "电气") || strings.Contains(text, "电机") || strings.Contains(text, "带电") || strings.Contains(text, "电") {
		notice += " 电气作业须由持证电工完成，禁止带电拆检。"
	}
	return notice
}

func CitationIDsAllowed(answer string, allowed map[string]bool) (string, bool) {
	for _, id := range kbIDPattern.FindAllString(answer, -1) {
		if !allowed[id] {
			return id, false
		}
	}
	return "", true
}

func IsNumbered(text string) bool {
	return numberedPattern.MatchString(strings.TrimSpace(text))
}
