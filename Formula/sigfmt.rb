class Sigfmt < Formula
  desc "Linter and formatter for Go function signatures"
  homepage "https://github.com/vsfedorenko/sigfmt"
  version "1.7.0"
  license "MIT"

  # Prebuilt release archives per platform (no bottles).

  on_macos do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.7.0/sigfmt_1.7.0_darwin_amd64.tar.gz"
      sha256 "dee8d8a2975ea8bc7410a6afd5d21df03dea6a8f875f1e1b29eeae1f871c3ec1"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.7.0/sigfmt_1.7.0_darwin_arm64.tar.gz"
      sha256 "34e1eac865f2635268765872e0b42add68b4adce6de3a0ecbc41fd9d6b39a383"
    end
  end

  on_linux do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.7.0/sigfmt_1.7.0_linux_amd64.tar.gz"
      sha256 "1791affb9b14c5140b14d993ca4bc6aa7b9e89d1fad2319ef4ea550e74e1ecfd"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.7.0/sigfmt_1.7.0_linux_arm64.tar.gz"
      sha256 "5e54c05f8d66e9fb6766f4ef75e6fdca26ddf52dbc6793c226116b7a15ec443c"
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
