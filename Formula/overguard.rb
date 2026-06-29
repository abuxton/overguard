class Overguard < Formula
  desc "Agentic pipeline guardrail scanner for GitHub projects"
  homepage "https://github.com/abuxton/overguard"
  version "0.1.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/abuxton/overguard/releases/download/v#{version}/overguard_Darwin_arm64.tar.gz"
      sha256 "PLACEHOLDER_DARWIN_ARM64_SHA256"
    else
      url "https://github.com/abuxton/overguard/releases/download/v#{version}/overguard_Darwin_x86_64.tar.gz"
      sha256 "PLACEHOLDER_DARWIN_AMD64_SHA256"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/abuxton/overguard/releases/download/v#{version}/overguard_Linux_arm64.tar.gz"
      sha256 "PLACEHOLDER_LINUX_ARM64_SHA256"
    else
      url "https://github.com/abuxton/overguard/releases/download/v#{version}/overguard_Linux_x86_64.tar.gz"
      sha256 "PLACEHOLDER_LINUX_AMD64_SHA256"
    end
  end

  def install
    bin.install "overguard"
  end

  def post_install
    ohai "Run 'overguard init' in your project directory to get started."
  end

  test do
    assert_match "overguard #{version}", shell_output("#{bin}/overguard version")
  end
end
