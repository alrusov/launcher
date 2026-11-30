package launcher

import (
	"errors"
	"io/fs"
	"os"
	"strings"

	"github.com/alrusov/log"
	"github.com/alrusov/misc"
)

//----------------------------------------------------------------------------------------------------------------------------//

// DefaultEnvFiles -- the standard chain in the loading order: global overrides, service overrides, multihost layer,
// template with defaults.
//
// The loading order is not the priority. Priority: .env-local > .env > layer > template.
//   - .env and .env-local contain plain assignments NAME=value: the later one wins, so .env-local overrides .env;
//   - the layer and the template contain only NAME=${NAME-default}: they fill in what is not set yet,
//     so they never override .env and .env-local.
var DefaultEnvFiles = []string{
	".env",
	".env-local",
	".env-template-multihost-${MULTIHOST-false}",
	".env-template",
}

var envFiles = DefaultEnvFiles

// SetEnvFiles -- replaces the default list of environment files. Must be called before Go().
// ${VAR}, ${VAR-default} and ${VAR:-default} in names are expanded using the already loaded files.
// The -env command line flag takes precedence.
func SetEnvFiles(list []string) {
	envFiles = list
}

//----------------------------------------------------------------------------------------------------------------------------//

// loadEnvFiles -- loads the files in order.
// strict (explicit -env): any error stops the loading and is returned.
// Otherwise a missing file is skipped silently and other errors are logged with WARNING level.
func loadEnvFiles(list []string, strict bool) error {
	for _, fn := range list {
		fn = expandEnvName(strings.TrimSpace(fn))
		if fn == "" {
			continue
		}

		err := misc.LoadEnv(fn)
		if err == nil {
			log.Message(log.DEBUG, "Environment file %s loaded", fn)
			continue
		}

		if strict {
			return err
		}

		if errors.Is(err, fs.ErrNotExist) {
			log.Message(log.DEBUG, "Environment file %s not found, skipped", fn)
			continue
		}

		log.Message(log.WARNING, "Environment file %s ignored: %s", fn, err)
	}

	return nil
}

// expandEnvName -- expands ${VAR}, ${VAR-default}, ${VAR:-default} and $VAR in a file name
func expandEnvName(s string) string {
	return os.Expand(s,
		func(expr string) string {
			name := expr
			def := ""
			colon := false
			hasDef := false

			if i := strings.Index(expr, ":-"); i > 0 {
				name, def, colon, hasDef = expr[:i], expr[i+2:], true, true
			} else if i := strings.Index(expr, "-"); i > 0 {
				name, def, hasDef = expr[:i], expr[i+1:], true
			}

			v, exists := os.LookupEnv(name)
			if hasDef && (!exists || (colon && v == "")) {
				return def
			}
			return v
		},
	)
}

//----------------------------------------------------------------------------------------------------------------------------//
