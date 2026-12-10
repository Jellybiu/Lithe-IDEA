package core

import "context"

// GitLocalExcludeContext identifies the file and matching mode used for local exclusions.
type GitLocalExcludeContext struct {
	GitCommonDirectory string
	IgnoreCase         bool
}

// GitLocalExcludeContextOf resolves exclude inputs on the host of the repository.
// A false result means the supplied root is outside Git.
func (c *Client) GitLocalExcludeContextOf(ctx context.Context, root string) (GitLocalExcludeContext, bool, error) {
	request := struct {
		Root              string `json:"root"`
		IncludeIgnoreCase bool   `json:"includeIgnoreCase"`
	}{Root: root, IncludeIgnoreCase: true}
	var response *struct {
		GitCommonDirectory string `json:"gitCommonDirectory"`
		IgnoreCase         *bool  `json:"ignoreCase"`
	}
	if err := c.Execute(ctx, "git.watchContext", request, &response); err != nil {
		return GitLocalExcludeContext{}, false, err
	}
	if response == nil {
		return GitLocalExcludeContext{}, false, nil
	}
	if response.IgnoreCase == nil {
		return GitLocalExcludeContext{}, false, &Error{
			Command: "git.watchContext", Code: CodeNotSupported,
			Message: "Git host did not report repository case sensitivity",
		}
	}
	return GitLocalExcludeContext{GitCommonDirectory: response.GitCommonDirectory, IgnoreCase: *response.IgnoreCase}, true, nil
}

// GitLocalExcludePlan returns the text to append to info/exclude for one
// repository-relative path, using the target Git repository's case setting.
func (c *Client) GitLocalExcludePlan(ctx context.Context, path string, existing []byte, ignoreCase bool) (string, error) {
	request := struct {
		Path           string `json:"path"`
		ExistingBase64 []byte `json:"existingBase64,omitempty"`
		IgnoreCase     bool   `json:"ignoreCase,omitempty"`
	}{Path: path, ExistingBase64: existing, IgnoreCase: ignoreCase}
	var response struct {
		Addition string `json:"addition"`
	}
	if err := c.Execute(ctx, "git.localExcludePlan", request, &response); err != nil {
		return "", err
	}
	return response.Addition, nil
}
