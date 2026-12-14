package features

// --- Long result lists ---

// The results cannot fit even after a `)` on its own line: they are
// wrapped, and the params stay on the first line.
func WrapResults(path string, mode int) (configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPathOnDisk string, modificationTime int64, err error) { // want "Signature can be formatted more compactly"
	return nil, nil, "", 0, nil
}

// Wrapped results pack several to a line.
func WrapManyResults(path string) (configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPath string, modificationTime int64, err error) { // want "Signature can be formatted more compactly"
	return nil, nil, "", 0, nil
}

// Params written one per line do not keep the results from being wrapped;
// the params are packed before them.
func WrapResultsOnePerLine(
	path string,
	mode int,
) (configurationByName map[string]string, warningsSeenWhileLoading []string, loadedFromPathOnDisk string, modificationTime int64, err error) { // want "Signature can be formatted more compactly"
	return nil, nil, "", 0, nil
}

// Results that are already wrapped and params one per line are left alone.
func AlreadyWrappedResults(
	path string,
	mode int,
) (
	configurationByName map[string]string, warningsSeenWhileLoading []string,
	loadedFromPathOnDisk string, err error,
) {
	return nil, nil, "", nil
}

// Interface methods wrap their results too.
type ResultsFetcher interface {
	Fetch(key string) (valueBytesByName map[string][]byte, revisionNumber int64, servedFromCache bool, servedByNode string, err error) // want "Signature can be formatted more compactly"
}

// A one-line function literal whose results fit once its body moves to its
// own lines is left alone: the body does not count against the results.
var resultsLiteral = func(path string) (configurationByName map[string]string, err error) { return nil, nil }

// With no params, nothing can move before the results: they are wrapped.
func DetermineRootDirectoriesForEveryModuleInTheWorkspace() (moduleRoots map[string]string, replacedRoots []string, err error) { // want "Signature can be formatted more compactly"
	return nil, nil, nil
}
