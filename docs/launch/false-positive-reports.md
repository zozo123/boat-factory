# VirusTotal false-positive reports (drafts, not sent)

Chocolatey moderation wrote on 2027-01-01 at 4:17 AM ET about boatfactory 12.5.0:

> Package virus scanning found that at least 1 file within, or downloaded by, the package has between 1 and 5 VirusTotal detections associated with it. This is not enough detections to prevent the approval of this package version.

The Chocolatey package contains only the nuspec and an install script. The install script downloads the Windows x64 release binary, so the flagged file is almost certainly that binary.

## Files and hashes (v12.5.0)

| File | SHA-256 | VirusTotal page |
| --- | --- | --- |
| boatfactory-windows-amd64.exe (downloaded by Chocolatey) | a863332dc825aca5d43ef4b0c45bff771b470196dbb6182b50a1d3ac11e3662a | https://www.virustotal.com/gui/file/a863332dc825aca5d43ef4b0c45bff771b470196dbb6182b50a1d3ac11e3662a |
| boatfactory-windows-arm64.exe | 1be78a3db9ce4293783d90c71c2c78012126469a148051904c60b17efa453b82 | https://www.virustotal.com/gui/file/1be78a3db9ce4293783d90c71c2c78012126469a148051904c60b17efa453b82 |

## Which engines flagged it

Not readable from here. The VirusTotal API needs a key, and the public page needs a browser check (reCAPTCHA). Open the VirusTotal pages above, note each engine that says malicious or suspicious and its label, and use the matching vendor form below. If a vendor is not listed, search "<vendor name> false positive submission".

What we checked in the file itself: it is a plain PE32+ console program with 7 sections, not packed (no UPX), with an application manifest that asks for normal user rights (asInvoker). It is not code-signed. In v12.5.0 the Windows version resource said ProductName "Blood" and version 0.0.23.0, which is the compiler's default. From v12.5.1 it says "Boat factory" and the release version.

## Draft report text

Subject: False positive: boatfactory <version> Windows binary, SHA-256 <hash>

Hello,

I am the author of Boat factory, an open-source MIT-licensed command-line tool: https://github.com/zozo123/boat-factory

Your engine flags the Windows binary <file name>, SHA-256 <hash>, from release <version>. I believe this is a false positive.

- The file is built by GitHub Actions from the public source in that repository. The build provenance can be checked with: gh attestation verify <file name> --repo zozo123/boat-factory
- The release publishes SHA-256 checksums in checksums.txt.
- The file is not packed or obfuscated.
- The tool runs coding tasks in temporary boat.dev sandboxes and asks a person to approve each change.

Please review and update the detection. Thank you.

Yossi Eliaz

## Vendor submission pages

| Vendor | Where to report a false positive |
| --- | --- |
| Microsoft Defender | https://www.microsoft.com/en-us/wdsi/filesubmission |
| Avast / AVG | https://www.avg.com/en-us/false-positive-file-form |
| Avira | https://www.avira.com/en/analysis/submit-suspicious-files |
| Bitdefender | https://www.bitdefender.com/consumer/support/answer/29358/ |
| ESET | https://support.eset.com/en/kb141 |
| G DATA | https://www.gdatasoftware.com/support/false-positive |
| Kaspersky | https://opentip.kaspersky.com/ (or https://virusdesk.kaspersky.com/) |
| Malwarebytes | https://www.malwarebytes.com/fp |
| McAfee / Trellix | https://www.trellix.com/en-us/about/newsroom/stories/research/submit-a-sample.html |
| Sophos | https://support.sophos.com/support/s/filesubmission |
| Symantec / Broadcom | https://symsubmit.symantec.com/ |
| Trend Micro | https://www.trendmicro.com/en_us/about/legal/detection-reevaluation.html |
| Any file, to see current detections | https://www.virustotal.com/gui/home/upload |

Check each page before sending; vendors move these forms.

## Draft Chocolatey review comment

The flagged file is the Windows x64 release binary that the install script downloads from our GitHub release (boatfactory-windows-amd64.exe, SHA-256 a863332dc825aca5d43ef4b0c45bff771b470196dbb6182b50a1d3ac11e3662a). It is built by GitHub Actions from the public MIT-licensed source, is not packed, and is not code-signed, which is the usual cause of a few heuristic detections. Each release binary has a checksum in checksums.txt and, from v12.5.1, a GitHub build provenance attestation that anyone can check with gh attestation verify.
