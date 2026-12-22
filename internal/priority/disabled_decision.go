package priority

// resolveDisabled 决定本轮 Disabled 与归属。
// preserve 冻结两者；外部禁用只有 desired=false 且 owned 时才解除。
func resolveDisabled(current bool, desired bool, owned bool, preserve bool) (bool, bool) {
	if preserve {
		return current, owned
	}
	switch {
	case desired && current:
		return true, owned
	case desired:
		return true, true
	case current && owned:
		return false, false
	case current:
		return true, false
	default:
		return false, false
	}
}

func ownedDisabled(options Options, authIndex string) bool {
	return options.OwnedDisabled[authIndex]
}

func applyDisabled(item *PlanItem, desired bool, options Options) {
	nextDisabled, nextOwned := resolveDisabled(
		item.Credential.Disabled,
		desired,
		ownedDisabled(options, item.Credential.AuthIndex),
		options.PreserveExternalDisabled,
	)
	item.Disabled = nextDisabled
	item.DisabledOwned = nextOwned
}
