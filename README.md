Additional custom packages

## Environment files

Before reading the config, `launcher.Go` loads environment files (`misc.LoadEnv`) from the working directory
in this order (`DefaultEnvFiles`):

1. `.env` -- global overrides, plain assignments `NAME=value`;
2. `.env-local` -- service overrides, plain assignments;
3. `.env-template-multihost-${MULTIHOST-false}` -- multihost layer, only `NAME=${NAME-default}`;
4. `.env-template` -- defaults, only `NAME=${NAME-default}`.

The loading order is not the priority. Priority: `.env-local` > `.env` > layer > template: among plain assignments
the later one wins, `${NAME-default}` only fills in what is not set yet.

`${VAR}`, `${VAR-default}` and `${VAR:-default}` in file names are expanded using the already loaded files.
A missing file is skipped, any other error (permission denied, syntax) is logged with WARNING level.

* `launcher.SetEnvFiles([]string{...})` before `launcher.Go` -- a different list for the service.
* `-env file1,file2` -- an explicit list; any error is fatal.
