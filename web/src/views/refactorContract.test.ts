import { describe, it } from 'node:test';
import assert from 'node:assert/strict';
import { existsSync, readFileSync } from 'node:fs';
import path from 'node:path';

function resolveWebRoot(): string {
  const cwd = process.cwd();
  if (existsSync(path.join(cwd, 'src/views/HomeView.vue'))) {
    return cwd;
  }
  return path.join(cwd, 'web');
}

const webRoot = resolveWebRoot();

function readWebFile(relPath: string): string {
  return readFileSync(path.join(webRoot, relPath), 'utf8');
}

function extractTemplate(sfc: string): string {
  const start = sfc.indexOf('<template>');
  const end = sfc.lastIndexOf('</template>');
  assert.ok(start !== -1 && end > start, 'Expected <template> block in SFC');
  return sfc.slice(start, end + '</template>'.length);
}

describe('ChronoLog polished UI & engineering contracts', () => {
  it('HomeView uses balanced 3-column desktop grid with above-the-fold QuickCapture/NoteCard, calendar rail and overview rail', () => {
    const homeSfc = readWebFile('src/views/HomeView.vue');
    const homeTpl = extractTemplate(homeSfc);

    assert.ok(homeTpl.includes('<DualCalendar'), 'HomeView must render <DualCalendar>');
    assert.ok(homeTpl.includes('<TagTree'), 'HomeView must render <TagTree>');
    assert.ok(homeTpl.includes('<HomeOverviewPanel'), 'HomeView must render <HomeOverviewPanel>');
    assert.ok(homeTpl.includes('<QuickCapture'), 'HomeView must render <QuickCapture>');
    assert.ok(homeTpl.includes('<NoteCard'), 'HomeView must render <NoteCard>');
    assert.ok(homeTpl.includes('data-home-sticky-dock'), 'HomeView must dock QuickCapture + Search cleanly at top');
    assert.match(homeTpl, /data-home-sticky-dock[\s\S]*?lg:sticky/, 'HomeView sticky dock must stay fixed on desktop scroll');
    const compactIdx = homeTpl.indexOf('class="xl:hidden mb-4 space-y-3"');
    const gridIdx = homeTpl.indexOf('xl:grid-cols-[264px_minmax(0,1fr)_312px]');
    assert.ok(compactIdx !== -1 && gridIdx !== -1 && compactIdx < gridIdx, 'Mobile overview toggle must sit outside 3-column grid so QuickCapture top stays flush');
    assert.match(
      homeTpl,
      /<QuickCapture[\s\S]*?:auto-focus="false"/,
      'HomeView must pass :auto-focus="false" to QuickCapture'
    );
    assert.equal(
      /按 Esc 收起/.test(homeTpl),
      false,
      'Mobile tag drawer must not show desktop-only Esc hint'
    );

    const overviewSfc = readWebFile('src/components/HomeOverviewPanel.vue');
    assert.match(overviewSfc, /calendarStore\.fetchOverview\(\)/);
    assert.match(overviewSfc, /stripMarkdownToPlainText/);
    assert.match(overviewSfc, /formatOverdueSpan/);
    assert.match(overviewSfc, /showAllReminders/);
    assert.match(overviewSfc, /notesStore\.completeReminder/);
  });

  it('ReviewsView removes permanent onboarding wall, deduplicates leading H1 title, and uses styled select', () => {
    const reviewsSfc = readWebFile('src/views/ReviewsView.vue');
    const reviewsTpl = extractTemplate(reviewsSfc);

    assert.equal(
      /ActivityHeatmap/.test(reviewsSfc),
      false,
      'ReviewsView must not import or render duplicate ActivityHeatmap'
    );
    assert.match(reviewsSfc, /stripLeadingDuplicateTitle/);
    assert.match(reviewsSfc, /extractActionItemsFromMarkdown/);
    assert.match(reviewsTpl, /data-review-scope-pulse/, 'ReviewsView must display live pre-review scope pulse');
    assert.match(reviewsTpl, /data-review-action-closure/, 'ReviewsView must provide post-review action closure panel');
    assert.match(reviewsTpl, /<SelectMenu/, 'Tag filter must use bespoke SelectMenu component');
    assert.match(reviewsSfc, /const showGuide = ref\(false\)/, 'Usage guide must be collapsed by default');
    assert.match(reviewsSfc, /STRATEGIC_LENSES/);
    assert.match(reviewsSfc, /applyQuickPromptChip/);
  });

  it('BigCalendarView renders full-page month/week calendar with multi-day spans and entry triggers', () => {
    const bigCalSfc = readWebFile('src/views/BigCalendarView.vue');
    assert.match(bigCalSfc, /layoutMultiDaySpansForWeek/);
    assert.match(bigCalSfc, /layoutTimedBlocksForDay/);
    assert.match(bigCalSfc, /新建时间段待办/);

    const dualCalSfc = readWebFile('src/components/DualCalendar.vue');
    assert.match(dualCalSfc, /\/calendar\/full/);
    const calViewSfc = readWebFile('src/views/CalendarView.vue');
    assert.match(calViewSfc, /\/calendar\/full/);
    const routerTs = readWebFile('src/router/index.ts');
    assert.match(routerTs, /\/calendar\/full/);
  });

  it('CalendarView pairs zero-overflow ActivityHeatmap with DateAnalyticsPanel and preserves anchorTodayYmd/sessionNonce guards', () => {
    const calendarSfc = readWebFile('src/views/CalendarView.vue');
    const calendarTpl = extractTemplate(calendarSfc);

    const heatmapIdx = calendarTpl.indexOf('<ActivityHeatmap');
    const analyticsIdx = calendarTpl.indexOf('<DateAnalyticsPanel');
    assert.ok(heatmapIdx !== -1 && analyticsIdx !== -1 && heatmapIdx < analyticsIdx);
    assert.match(calendarTpl, /:emit-only="true"/);
    assert.match(calendarTpl, /:selected-date="inspectedDate"/);

    const heatmapSfc = readWebFile('src/components/ActivityHeatmap.vue');
    assert.match(heatmapSfc, /gridTemplateColumns:\s*`repeat\(\$\{weeks\.length\},\s*minmax\(0,\s*1fr\)\)`/);
    assert.match(heatmapSfc, /scrollHeatmapToLatestOnNarrow/);

    const analyticsSfc = readWebFile('src/components/DateAnalyticsPanel.vue');
    assert.match(analyticsSfc, /stripMarkdownToPlainText/);
    assert.match(analyticsSfc, /isLinkedReminderNote/);
    assert.match(analyticsSfc, /关联今日待办/);
    assert.match(
      analyticsSfc,
      /!calendarStore\.analyticsStartDate\s*&&\s*!calendarStore\.analyticsEndDate[\s\S]*?serverTodayYmd\.value\s*=\s*next\.end_date/,
      'serverTodayYmd must only be captured from unparameterized default analytics queries'
    );
    assert.match(
      analyticsSfc,
      /calendarStore\.sessionNonce[\s\S]*?serverTodayYmd\.value\s*=\s*''/,
      'serverTodayYmd must reset on sessionNonce change'
    );
    assert.match(
      analyticsSfc,
      /const anchorTodayYmd = computed\(\(\)\s*=>\s*\{\s*return\s+serverTodayYmd\.value\s*\|\|\s*calendarStore\.overview\?\.today\s*\|\|\s*formatYmd\(new Date\(\)\)/,
      'anchorTodayYmd must anchor to serverTodayYmd / overview.today / formatYmd(new Date())'
    );
  });

  it('SettingsView omits Appearance/Theme section (kept in Navbar), hides dev debug chrome, and Router resets scroll', () => {
    const settingsSfc = readWebFile('src/views/SettingsView.vue');
    assert.equal(/外观主题/.test(settingsSfc), false, 'SettingsView must remove 外观主题 section');
    assert.equal(/THEME_OPTIONS/.test(settingsSfc), false, 'SettingsView must not reference THEME_OPTIONS');
    assert.equal(/useThemeStore/.test(settingsSfc), false, 'SettingsView must not import useThemeStore');
    assert.equal(
      /import\.meta\.env\.DEV/.test(settingsSfc),
      false,
      'SettingsView must not expose Android/dev debug chrome to regular Web users via import.meta.env.DEV'
    );

    const navbarSfc = readWebFile('src/components/Navbar.vue');
    assert.match(navbarSfc, /useThemeStore/);
    assert.match(navbarSfc, /THEME_OPTIONS/);

    const routerTs = readWebFile('src/router/index.ts');
    assert.match(routerTs, /scrollBehavior/);
  });

  it('keeps app version synchronized across VERSION, web, server and Android Gradle/MainActivity', () => {
    const repoRoot = path.resolve(webRoot, '..');
    const canonicalVersion = readFileSync(path.join(repoRoot, 'VERSION'), 'utf8').trim();
    assert.match(canonicalVersion, /^\d+\.\d+\.\d+$/, 'VERSION file must use SemVer X.Y.Z');

    const pkg = JSON.parse(readWebFile('package.json')) as { version?: string };
    assert.equal(pkg.version, canonicalVersion, 'web/package.json version must match VERSION');

    const gradle = readWebFile('android/app/build.gradle');
    assert.match(
      gradle,
      new RegExp(`versionName\\s+"${canonicalVersion.replace(/\./g, '\\.')}"`),
      'Android build.gradle versionName must match VERSION'
    );

    const mainActivity = readWebFile(
      'android/app/src/main/java/space/uufang/chronolog/MainActivity.java'
    );
    assert.match(
      mainActivity,
      new RegExp(`return\\s+"${canonicalVersion.replace(/\./g, '\\.')}"`),
      'MainActivity.java fallback version must match VERSION'
    );

    const serverVersionGo = readFileSync(
      path.join(repoRoot, 'server/internal/version/version.go'),
      'utf8'
    );
    assert.match(
      serverVersionGo,
      new RegExp(`var\\s+Version\\s*=\\s*"${canonicalVersion.replace(/\./g, '\\.')}"`),
      'server/internal/version/version.go must match VERSION'
    );

    const settingsSfc = readWebFile('src/views/SettingsView.vue');
    assert.match(settingsSfc, /resolveClientAppVersion/);
  });
});
