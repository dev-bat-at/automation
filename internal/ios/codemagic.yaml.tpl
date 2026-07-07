workflows:
  ios-testflight:
    name: iOS TestFlight (automation)
    max_build_duration: 60
    instance_type: mac_mini_m2
    integrations:
      app_store_connect: {{ASC_INTEGRATION}}
    environment:
      ios_signing:
        distribution_type: app_store
        bundle_identifier: "{{BUNDLE_ID}}"
{{ENV_FLUTTER}}      xcode: latest
      cocoapods: default
    scripts:
{{FVM_SETUP}}      - name: Get Flutter packages
        script: {{FLUTTER_CMD}} pub get
      - name: Install pods
        script: |
          find . -name "Podfile" -execdir pod install \;
      - name: Set up code signing settings on Xcode project
        script: xcode-project use-profiles
      - name: Flutter build IPA
        script: |
          {{FLUTTER_CMD}} build ipa --release \
            --export-options-plist=$HOME/export_options.plist
    artifacts:
      - build/ios/ipa/*.ipa
      - /tmp/xcodebuild_logs/*.log
    publishing:
      app_store_connect:
        auth: integration
        submit_to_testflight: true
        beta_groups:
          - Internal Testers

  android-release:
    name: Android Release (automation)
    max_build_duration: 60
    instance_type: mac_mini_m2
    environment:
{{ENV_FLUTTER}}      java: 17
    scripts:
{{FVM_SETUP}}      - name: Get Flutter packages
        script: {{FLUTTER_CMD}} pub get
      - name: Build App Bundle
        script: {{FLUTTER_CMD}} build appbundle --release
    artifacts:
      - build/app/outputs/bundle/release/*.aab
