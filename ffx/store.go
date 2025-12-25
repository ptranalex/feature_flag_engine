package ffx

type store struct {
	flags map[string]*compiledFlag
}

type compiledFlag struct {
	enabled   bool
	rolloutPc int
	rules     []compiledRule
}

type compiledRule struct {
	attribute string
	operator  Operator

	equalsValue string
	set         map[string]struct{} // for in / not_in
}


