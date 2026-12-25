class Sigfmt < Formula
  desc "Linter and formatter for Go function signatures"
  homepage "https://github.com/vsfedorenko/sigfmt"
  version "1.9.0"
  license "MIT"

  # Prebuilt release archives per platform (no bottles).

  on_macos do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.9.0/sigfmt_1.9.0_darwin_amd64.tar.gz"
      sha256 "157520208ffbd6d2beb2b0243c5ea690b248718b8f3bffb465bd67e9a1d32e1b"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.9.0/sigfmt_1.9.0_darwin_arm64.tar.gz"
      sha256 "3eb8c52c753aabbf52d30cccb75e7b9cf7111605d60340da2338b90df4f5c256"
    end
  end

  on_linux do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.9.0/sigfmt_1.9.0_linux_amd64.tar.gz"
      sha256 "a100cac06b4c1e77397a6b142de4aa20a8a8a7655e95f239d6b3cb68ab6e7d4c"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.9.0/sigfmt_1.9.0_linux_arm64.tar.gz"
      sha256 "3f439d7bcfd42b4dc6d7044ce6b845adfebb70adb87a2a1f967e9b0b6ee04b30"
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
