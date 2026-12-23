{{$p := package "rubygems" "urnetwork" -}}
{{if $p.Live}}{{template "published" $p}}

## Install with the native package manager

```sh
{{$p.InstallCommand}}
```

Bundler: `gem "urnetwork"` in the Gemfile, then `bundle install`. Ruby code loads it with `require "urnetwork"`. The examples pin the version in their Gemfiles.{{else}}{{template "unpublished" $p}}{{end}}

## GitHub and local builds

```sh
git clone https://github.com/urnetwork/sdk
{{template "local-version" $p}}make -C sdk/ruby
gem install sdk/ruby/dist/artifacts/*.gem
```

{{if $p.Live}}`SDK_PACKAGE_VERSION` gives your build the version that the examples pin.{{else}}Ruby code loads it with `require "urnetwork"`.{{end}} {{template "native-build"}}

Bundler supports `gem "urnetwork", git: "https://github.com/urnetwork/sdk", ref: "<commit>", glob: "ruby/*.gemspec"` after preparing the native runtime in the checkout. Bare gem install does not accept Git dependencies.
