package features

func Tags() (tags []string) {
	if CMFA {
		tags = append(tags, "cmfa")
	}
	if WithLowMemory {
		tags = append(tags, "with_low_memory")
	}
	if WithGVisor {
		tags = append(tags, "with_gvisor")
	}
	return
}
