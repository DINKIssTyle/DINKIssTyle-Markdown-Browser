# DKST 마크다운 브라우저 소개

<p align="center">
  <img src="frontend/public/icon-192.png" width="128">
</p>

<p align="center">
  <strong>가볍고 우아한 크로스 플랫폼<br>마크다운 뷰어 및 에디터!</strong>
</p>

<div align="center"><b>iOS/iPadOS</b><br><a href="https://apps.apple.com/kr/app/dkst-markdown-browser/id6799445013" target="blank"><img src="doc/appstore2.png" alt="" width="120"></a><br><br></div>


## NEWS

### ✨ 새로운! 버전 2.0!
- **AI 지원**: 마크다운 문서를 작성하고 편집할 수 있는 AI 비서 기능.
- **몰입 상태(Flow State)**: 작업 흐름을 방해하지 않는 연속 작성 마크다운 에디터.
<p align="center">
  <img src="frontend/public/img/200_ai_01.gif" width="90%">
</p>
<p align="center">
  <img src="frontend/public/img/200_ai_02.gif" width="90%">
</p>
<p align="center">
  <img src="frontend/public/img/200_ai_03.gif" width="90%">
</p>

---
# FEATURES

이 문서는 DKST Markdown Browser의 기능을 설명합니다.  
DKST Markdown Browser는 마크다운 문서를 읽고, 편집하거나 새로 작성할 수 있습니다.

## Common

- **마크다운 열기**: 마크다운 문서를 열 수 있습니다.
- **사이드바 - 파일트리**: 열린 문서의 디렉토리 구조를 탐색할 수 있습니다.
- **사이드바 - 검색**: 열린 문서 및 하위 폴더에서 키워드를 검색할 수 있습니다.
- **이미지 뷰어**: 파일 트리를 통해 열린 이미지를 탐색하고 확대/축소하는 등의 기본 기능을 제공합니다.
- **키보드 접근성**: 대부분의 기능은 키보드를 이용해 접근하거나 이동이 가능합니다.
- **지원하는 확장자**:`.md`, `.markdown`


## Reader
#### DKST Markdown Browser는 하이퍼링크화 된 마크다운 문서 브라우징에 탁월하며, 아래와 같은 기능들이 제공합니다.

- **사이드바 - 아웃라인**: 마크다운 문서의 구조를 시각적으로 보여주고 목차처럼 정리하여 해당 위치로 빠르게 이동할 수 있습니다.
- **하이퍼링크 탐색**: 하이퍼링크화된 마크다운 문서를 웹 브라우저처럼 탐색할 수 있습니다.
- **홈 기능**: 처음 열린 문서가 홈이 되며, 하이퍼링크로 다른 문서로 이동하더라도 다시 홈으로 쉽게 돌아올 수 있습니다.
- **글자 크기 조절**: 버튼 또는 키보드 단축키로 문서의 글자 크기를 쉽게 조절할 수 있습니다.
- **라이트, 다크 테마**: 사용자 취향에 따라 밝은 테마와 어두운 테마를 선택할 수 있습니다.
- **인쇄 기능**: 문서를 인쇄할 수 있습니다.
- **랜더링 엔진**: `Marked`, `Remark` 중 선택할 수 있습니다.
  - 랜더링 하는 항목
    - **수식**: `katex*`를 이용해서 LaTeX 수식을 HTML로 렌더링합니다.
    - **다이어그램**: `Mermaid`를 이용해서 Mermaid 코드블록을 SVG로 랜더링합니다.
    - **Syntax Highlight**: `highlight.js`를 이용해서 코드블록을 랜더링 합니다.


 


## Editor

#### DKST Markdown Browser는`CodeMirror`를 내장하여 현대적인 마크다운 문서 편집 환경을 제공합니다.

- **Syntax Highlight**: 편집 가독성을 향상시키는 Syntax Highlight 기능을 지원하며, 설정에서 프리셋을 선택하거나 사용자 맞춤형 컬러 팔레트를 구성할 수 있습니다.
- **`/` 단축키**: 편집 도중 `/`키를 입력하여 마우스 클릭없이 툴바 도구들을 이용할 수 있습니다.
- **링크 삽입**: `URL` 또는 `로컬 문서`를 쉽게 삽입할 수 있습니다. `로컬 문서`를 삽입하면 상대 경로로 입력되어 문서 작성을 편리하게 해줍니다.
- **이미지 삽입**: `URL` 또는 `로컬 이미지`를 쉽게 삽입할 수 있습니다. `로컬 이미지`를 삽입하면 상대 경로로 입력되어 문서 작성을 편리하게 해줍니다.
- **사이드바 - 파일 트리를 이용한 삽입**: 파일 트리에서 문서, 파일 또는 이미지를 선택하고 마우스 우클릭 메뉴를 활용하면 해당 아이템을 편집기 커서 위치에 바로 삽입할 수 있습니다.
- **지능적인 삽입 경로 판단**: 문서나 이미지가 삽입될 때 경로에 공백이 포함되는 경우, 범용성을 위해 `<`와 `>`로 감쌉니다.
- **편집 중 하이퍼링크로 이동한 문서**: 편집 중인 문서에서 하이퍼링크를 클릭하면 해당 문서가 뷰어에 표시되며, 다시 편집 중인 문서로 돌아오거나 해당 문서를 새 탭으로 열 수 있는 플로팅 버튼이 제공됩니다.
- **편집기와 뷰어 스크롤 동기화**: 편집 화면의 스크롤과 렌더링된 뷰어의 스크롤 위치를 동기화합니다. 옵션에서 비활성화할 수 있습니다.
- **찾기 및 바꾸기**: 편집 중인 문서의 텍스트를 검색하거나, 일괄 대치할 수 있습니다.
- **CJK 호환 모드**: `CodeMirror`와 한중일 입력기의 `Marked Text`입력 방식과 호환성을 위한 모드로 제공하며, 불필요한 빈줄 생성을 방지합니다.
- **편집기 글자 크기 조절**: 버튼 또는 키보드 단축키로 편집창의 글자 크기를 쉽게 조절할 수 있습니다.


>[!TIP] [기본 단축키](frontend/public/SHORTCUTS.md)에 대해 알아보세요. 단축키를 사용하면 매우 편리합니다.


## Editor with AI Assist
DKST Markdown Browser 는 Local LLM 을 활용한 AI 어시스트를 제공하며, 이 기능을 설정하고 켜거나 끄려면 에디터 설정의 AI 항목을 확인해 주세요.

- **AI 기능 툴바**: 기능이 활성화 되면 에디터 좌측하단에 `AI`플로팅 버튼이 표시됩니다.
  - AI 버튼을 클릭해 기능을 일시 정지할 수 있습니다.
  - 펼침 버튼을 클릭해 AI 기능 툴바를 모두 표시하거나, 접을 수 있습니다.
     - **온도**: 온도를 조절하여 AI 응답의 창의성을 조절할 수 있습니다. 온도가 높을수록 AI는 창의적인 응답을 작성합니다.
     - **Autocomplete**: Fill-in-the-Middle (FIM) 기능을 켜거나 끕니다. 제대로 작동하기 위해서는 적절한 LLM 모델을 선택하여야 합니다.
     - **Context+**: 사용자를 어시스트 하기 위해서 선택한 텍스트의 전후 내용의 일부를 문맥으로 사용합니다. 더 많은 문맥 예산과 처리 시간이 필요할 수 있습니다.
     - **Github Compatible**: GitHub용 문서를 작성한다면 AI가 GitHub Flavored Markdown (GFM) 스펙에 맞는 어시스트를 시도합니다.
     - **Talk to me**: AI가 사용자 응답을 처리하고 **매번** 처리 내용을 짧게 보고합니다.



### AI 기능 사용 따라해보기

#### 텍스트 선택 AI 어시스트 받기
1. 편집 중인 문장을 선택하세요. 문장을 선택하는 것으로도 AI 프롬프트 창이 뜹니다.
1. `/`키를 눌러 바로 프롬프트 창에 프롬프트를 입력할 수 있습니다.
1. 다음과 같이 가볍게 시작해보세요. `문장 개선`, `영어로 번역`
1. 선택했던 문장이 개선되거나, 번역 되었을 것 입니다.

프롬프트 예문: "표로 정리해주세요", "div로 감싸서 중앙정렬 폭 128px", "소문자로 변경", "문장을 쉽게 풀어서 재작성", "맞춤법 검사", "다이어그램으로 그려주세요"

#### 텍스트 선택 없는 AI 어시스트 받기
1. `/`를 입력하고 `Ask AI`를 선택(엔터키)하면, AI 프롬프트 창이 뜹니다.
1. 단축키를 눌러 AI 프롬프트를 호출할수도 있습니다. `CTRL+/` 또는 `⌘+/`
1. 다음과 같이 가볍게 시작해보세요. `과일과 야채 각각 10개를 표로 입력`, `사과의 효능을 마크다운 형식으로 꾸며서 짧게 작성`
1. 표로 정리 된 과일과 야채 또는, LLM 응답스러운 사과의 효능을 보실 수 있게 되었을 것입니다.

프롬프트 예문: "코드블록 안에 고양이를 그리세요", "파이선 헬로우 월드 예제 작성"

>[!Note] DKST Markdown Browser에서 작동하는 LLM은 대화의 문맥을 저장하지 않습니다. 이는 도구로서의 역할에 충실하기 위함이며, 이전 대화 내용도 기억하지 못합니다. 또한, 인터넷이나 현재 시간, 위치 등 어떤한 외부 정보도 참고할 수 없습니다.

- **권장 LLM 모델**
   - **3B~4B** 정도 규모의 `Reasoning`이 없거나 끌 수 있는 LLM 모델을 사용하세요.
   - **AI 어시스트의 품질**은 사용하는 LLM 모델에 따라 매우 다를 수 있습니다.








## 다운로드
최신 릴리스 실행 파일은 [여기를 클릭하여 다운로드](https://github.com/DINKIssTyle/DINKIssTyle-Markdown-Browser/releases)하세요.


## 설치

### Windows
실행 파일을 원하는 위치로 이동하여 사용하십시오.

### macOS
DMG 파일을 마운트하고 앱을 응용프로그램 폴더로 이동하여 사용하십시오.

### Linux (Ubuntu, CentOS 등)
실행 파일을 실행한 후, 시작 페이지 하단의 설치 링크를 클릭하여 설치를 완료하세요.





## 후원
<div>
<a href="https://github.com/sponsors/DINKIssTyle">
    <img src="https://img.shields.io/badge/Sponsor-EA4AAA?style=for-the-badge&logo=github-sponsors&logoColor=white" alt="Sponsor">
  </a>
  <br> 후원은 제가 이 프로젝트를 계속 개선하는 데 도움이 됩니다. — 그리고 집에서 문제를 일으키지 않고 침대에서도 밤늦게 작업할 수 있는 완벽하게 타당한 구실을 얻게 해줍니다.
</p><br></div>


## 고급 사용자


### 전제 조건

- **Go**: 버전 1.25 이상
- **Wails** — Wails CLI v3.1.0 / Go `github.com/wailsapp/wails/v3` v3.0.0-beta.6
- **Node.js**: 버전 18 이상 (npm 포함)
- **CGO 도구**: 네이티브 컴파일에 필요 (예: GCC 또는 Clang)

### 소스에서 빌드하기

#### macOS에서 모든 플랫폼 빌드

Go 1.25 이상, Wails CLI v3, npm, Xcode 26+, Android SDK/NDK, JDK 17 이상, Docker(BuildKit)가 설치된 Mac에서 실행합니다.

```bash
./build-all.sh
```

macOS Universal, Windows x64, Linux x64, iOS/iPadOS 시뮬레이터 앱, Android 범용 APK를 순서대로 빌드합니다. 결과물은 `dist/<플랫폼>/`에, 로그는 `dist/logs/`에 저장됩니다. 한 플랫폼에서 실패해도 나머지 빌드를 계속하고 최종 종료 코드로 실패를 알립니다. 서명 및 아키텍처 옵션은 `./build-all.sh --help`에서 확인하세요.

```bash
./build-all.sh --dry-run
./build-all.sh windows linux
IOS_MODE=ipa ANDROID_FORMAT=aab ./build-all.sh ios android
```

#### macOS
macOS 빌드 스크립트는 범용 바이너리(선택한 경우)를 생성하고 애플리케이션 번들(`.app`)을 처리합니다.
```bash
chmod +x build-macOS.sh
./build-macOS.sh [arm64 | amd64 | universal]
```

#### Windows
Windows 빌드 스크립트는 아이콘이 포함된 실행 파일(`.exe`)을 생성합니다.
```cmd
build-Windows.bat [amd64 | arm64 | 386]
```

#### Linux
Linux 빌드 스크립트는 특정 아키텍처에 맞는 바이너리를 생성합니다.
```bash
chmod +x build-Linux.sh
./build-Linux.sh [amd64 | arm64 | arm]
```

#### iOS / Xcode

컴퓨터와 저장소 위치에 관계없이 Xcode 빌드가 가능하도록 구성한 방법은 [Wails3 iOS/Xcode 휴대형 스캐폴딩 지침](doc/wails3-ios-xcode-scaffolding.md)을 참조하십시오.

## 라이선스

**DINKIssTyle** 제작.
Copyright (c) 2026 DINKI'ssTyle. 모든 권리 보유.
오픈 소스 라이브러리 라이선스는 `THIRD-PARTY-NOTICES.md`를 참조하십시오.
