# Offline speaker verification

The Android app uses sherpa-onnx 2.0.4 (Apache-2.0) and the 3D-Speaker CAMPPlus Chinese/English advanced speaker embedding model (Apache-2.0). The original license texts are included in this directory.

- Runtime: https://github.com/k2-fsa/sherpa-onnx/releases/tag/v2.0.4
- Model distribution: https://github.com/k2-fsa/sherpa-onnx/releases/tag/speaker-recongition-models
- Original model project: https://github.com/modelscope/3D-Speaker

`scripts/prepare-voiceprint.py` pins both asset SHA256 digests. Downloaded binaries remain in `.build`; the Android package includes the model and runtime, never user recordings. Enrollment stores only an encrypted local embedding. No biometric authentication or guaranteed speaker isolation is claimed. Re-distributors must retain the license notices.
