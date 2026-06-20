# modlet

From the middle english suffix *-let*, a *modlet* is a small moderator. It is a small piece of software that performs moderation on the platform, and can also reward those who report bad content. It is a small, lightweight, and easy-to-use tool that can be used to help keep the platform safe and enjoyable for everyone.

Did I forget saying it's packed with agentic AI functionality?

## Building it

*Just use nix*:

```sh
nix build .
```

If you badly want to use another build system, you can use the regular `go build` command, but you'll need to ensure dependencies are installed.

## Using it

The API provides a `/scalar` endpoint that you can use for documentation and testing.

## Contributing

We use nix flakes to provide dependencies across developers.

### Using direnv

We **highly** recommend using [direnv](https://direnv.net/) to automatically load the environment variables for the project. You can install it with your package manager of choice, and then run `direnv allow` in the project root to enable it.

```sh
echo "use flake" > .envrc
```

```sh
direnv allow
```

### Building the project

Regular go builds command will work just fine, and are recommended while developing. However, as we use nix flakes for building it to ensure that all dependencies are available, we recommend using the following command to build the project:

```sh
nix build .
```

As other packages are added, the command may look different and you may need to explicitly tell which package you wish to build:

```sh
nix build .#modlet-subapp
```
