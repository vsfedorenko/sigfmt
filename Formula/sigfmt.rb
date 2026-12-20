class Sigfmt < Formula
  desc "Linter and formatter for Go function signatures"
  homepage "https://github.com/vsfedorenko/sigfmt"
  version "1.6.0"
  license "MIT"

  # Prebuilt release archives per platform (no bottles).

  on_macos do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.6.0/sigfmt_1.6.0_darwin_amd64.tar.gz"
      sha256 "40df83297a0038b574599b5df7d7fc9317fb31bec4dc0dfc1dcfe4f32095c7b8"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.6.0/sigfmt_1.6.0_darwin_arm64.tar.gz"
      sha256 "1e21c3bf9b9ad557da9dda4f582f14d7bd7f9e595142d79ebb5145ceb8c3ca96"
    end
  end

  on_linux do
    if Hardware::CPU.intel?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.6.0/sigfmt_1.6.0_linux_amd64.tar.gz"
      sha256 "6d34b403551ab31bf175261089707915304042b3d54f6b3e059ce30d4cd4a494"
    end
    if Hardware::CPU.arm?
      url "https://github.com/vsfedorenko/sigfmt/releases/download/v1.6.0/sigfmt_1.6.0_linux_arm64.tar.gz"
      sha256 "a0b55286de6d698dab115ec35af48ff3c879003acf2d830a123c0c25b04dff51"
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
