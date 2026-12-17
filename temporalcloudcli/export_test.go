package temporalcloudcli

import "golang.org/x/oauth2"

// SignupAuthorizeParams exposes CloudSignupCommand.authorizeParams to tests.
func SignupAuthorizeParams(c *CloudSignupCommand) []oauth2.AuthCodeOption {
	return c.authorizeParams()
}

// SignupResultStatus exposes the status signupResultFor picks to tests.
func SignupResultStatus(waitErr error) (string, error) {
	result, err := signupResultFor(waitErr)
	return result.Status, err
}

// SignupEmailVerificationRequired exposes CloudSignupCommand.emailVerificationRequired to tests.
func SignupEmailVerificationRequired(c *CloudSignupCommand, loginErr error) (status, nextCommand string, err error) {
	result, err := c.emailVerificationRequired(loginErr)
	return result.Status, result.NextCommand, err
}
