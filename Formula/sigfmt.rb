class Sigfmt < Formula
  desc "Linter and formatter for Go function signatures"
  homepage "https://github.com/vsfedorenko/sigfmt"
  version "1.8.0"
  license "MIT"

  # Prebuilt release archives per platform (no bottles).

  on_macos do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.8.0/sigfmt_1.8.0_darwin_amd64.tar.gz"
      sha256 "12ccac4637f9fb5163b06e78cf1afd3b1811e133438de9b344ce88c560b234b0"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.8.0/sigfmt_1.8.0_darwin_arm64.tar.gz"
      sha256 "be38c5d336cf306374a54517d09eeac857f69431f41a635737d1ee35e5a6919d"
    end
  end

  on_linux do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.8.0/sigfmt_1.8.0_linux_amd64.tar.gz"
      sha256 "2a681a120ad9b136ba667df7d90d070344cd330a876ab60b81bd0554c0a1d22b"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.8.0/sigfmt_1.8.0_linux_arm64.tar.gz"
      sha256 "19df6a244aa40dca34986304f6214ada5962e13bf1ea90f19d452f8d533cd1fb"
    end
  end

  def install
    bin.install "sigfmt"
  end

  test do
    (testpath/"sample.go").write <<~EOS
      package main

      func Add(
      \ta int,
      \tb int,
      ) int {
      \treturn a + b
      }
    EOS
    # Like gofmt: -l lists the files whose signatures would change.
    assert_includes shell_output("#{bin}/sigfmt -l #{testpath}/sample.go"),
                    "sample.go"
  end
end
