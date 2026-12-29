# NIST's ACVP test cases

The files here are the National Institute of Standards and Technology's, the source of which is acknowledged: the `internalProjection.json`, questions and answers together, of sixteen directories of `gen-val/json-files/` in [usnistgov/ACVP-Server](https://github.com/usnistgov/ACVP-Server), each named for its directory, at commit `c719d09ba78c58c8a2083f0967c23fafb2e088bc`, unchanged. ACVP is the protocol by which NIST validates implementations; running its cases is no validation.

| File | What the tests run of it |
|---|---|
| `HMAC-*-2.0.json` | every case, 150 for each of ten hashes: codes cut short to the length each names |
| `PBKDF-1.0.json` | every case, 50 over SHA-224 |
| `ACVP-AES-GCM-1.0.json` | 30 of its 60 cases, of AES-128 and an empty message: the others have nonces and tags of lengths `x/crypto/aead` does not take |
| `EDDSA-*-1.0.json` | the cases of Ed25519: 3 of `KeyGen`, 4 of `KeyVer`, 42 of `SigGen` and 5 of `SigVer`; the others are of Ed448 and of Ed25519ph, which `x/crypto/ed25519` does not have |

To update them, replace each file with the one of a newer commit, and change the commit above and the counts in the tests.

## NIST's notice

NIST-developed software is provided by NIST as a public service. You may use, copy, and distribute copies of the software in any medium, provided that you keep intact this entire notice. You may improve, modify, and create derivative works of the software or any portion of the software, and you may copy and distribute such modifications or works. Modified works should carry a notice stating that you changed the software and should note the date and nature of any such change. Please explicitly acknowledge the National Institute of Standards and Technology as the source of the software.

NIST-developed software is expressly provided "AS IS." NIST MAKES NO WARRANTY OF ANY KIND, EXPRESS, IMPLIED, IN FACT, OR ARISING BY OPERATION OF LAW, INCLUDING, WITHOUT LIMITATION, THE IMPLIED WARRANTY OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE, NON-INFRINGEMENT, AND DATA ACCURACY. NIST NEITHER REPRESENTS NOR WARRANTS THAT THE OPERATION OF THE SOFTWARE WILL BE UNINTERRUPTED OR ERROR-FREE, OR THAT ANY DEFECTS WILL BE CORRECTED. NIST DOES NOT WARRANT OR MAKE ANY REPRESENTATIONS REGARDING THE USE OF THE SOFTWARE OR THE RESULTS THEREOF, INCLUDING BUT NOT LIMITED TO THE CORRECTNESS, ACCURACY, RELIABILITY, OR USEFULNESS OF THE SOFTWARE.

You are solely responsible for determining the appropriateness of using and distributing the software and you assume all risks associated with its use, including but not limited to the risks and costs of program errors, compliance with applicable laws, damage to or loss of data, programs or equipment, and the unavailability or interruption of operation. This software is not intended to be used in any situation where a failure could cause risk of injury or damage to property. The software developed by NIST employees is not subject to copyright protection within the United States.
