// PTTests - the Portal app's Core/ and the shared DevPortal/ client on the Mac (tools/ios test): the
// catalog and profile as the portal's API sends them (docs/api.md), what each answer means, the news a
// notification announces, the offline copy, and a refresh with a transport of its own (no portal needed).
#import <Foundation/Foundation.h>
#import "PTJSON.h"
#import "PTCatalog.h"
#import "PTProfile.h"
#import "PTPortal.h"
#import "PTNews.h"
#import "PTCache.h"
#import "PTState.h"

void DPTestsRun(int *checks, int *failures);   // DPTests.m: DevPortal/

static int checks, failures;
#define CHECK(cond, ...) do { checks++; if (!(cond)) { failures++; printf("  FAIL  %s:%d: ", __FILE__, __LINE__); printf(__VA_ARGS__); printf("\n"); } } while (0)

static NSData *json(id o) { return [NSJSONSerialization dataWithJSONObject:o options:0 error:nil]; }

static NSDictionary *appJSON(NSString *bundle, NSString *build, NSArray *installs) {
    NSString *page = [@"https://apps.example.ts.net/apps/" stringByAppendingString:bundle];
    return @{@"bundle": bundle, @"name": [bundle substringFromIndex:[bundle rangeOfString:@"." options:NSBackwardsSearch].location + 1],
             @"version": @"0.1", @"build": build, @"notes": @"Neu", @"page": page,
             @"install": @"itms-services://?action=download-manifest&url=https%3A%2F%2Fapps.example.ts.net%2Fapps%2Fx%2Fmanifest.plist",
             @"published": @"2026-12-05T20:10:00.5Z", @"size": @1834522, @"minOS": @"15.0", @"families": @[@1, @2],
             @"icon": [page stringByAppendingFormat:@"/%@.png", build], @"profileExpires": @"2027-12-05T10:00:00Z",
             @"previous": @{@"version": @"0.1", @"build": @"6", @"notes": [NSNull null], @"published": @"2026-12-01T08:00:00+01:00",
                            @"install": @"itms-services://?action=download-manifest&url=x"},
             @"installs": installs};
}

static NSDictionary *catalogJSON(NSString *device, NSString *sofaBuild) {
    return @{@"apps": @[appJSON(@"tools.robs.sofa", sofaBuild, @[@{@"device": @"nPhone", @"build": @"7", @"at": @"2026-12-05T21:00:00Z"},
                                                                 @{@"device": @"nPad", @"build": sofaBuild}]),
                        appJSON(@"tools.robs.xournal", @"3", @[]), @{@"bundle": @"broken"}],
             @"device": device ?: [NSNull null],
             @"devices": @[@{@"id": @"nPad", @"name": @"ipad", @"os": @"iOS", @"model": @"iPad13,18", @"seen": @"2026-12-05T21:00:00Z"},
                           @{@"id": @"nPhone", @"name": @"iphone", @"os": @"iOS", @"model": @""}, @{@"name": @"no id"}]};
}

static void testJSON(void) {
    NSDate *d = PTDate(@"2026-12-05T20:10:00Z");
    CHECK(d && d.timeIntervalSince1970 == 1796501400, "Z: %f", d.timeIntervalSince1970);
    CHECK(PTDate(@"2026-12-05T21:10:00.25+01:00").timeIntervalSince1970 == 1796501400.25, "offset and fraction");
    CHECK(!PTDate(@"0001-01-01T00:00:00Z") && !PTDate(@"yesterday") && !PTDate(@"2026-12-05 20:10:00Z") && !PTDate(@5), "not dates");
    CHECK(PTURL(@"https://a.example/x", nil) && !PTURL(@"http://a.example/", nil) && !PTURL(@"https:///x", nil), "https URLs");
    CHECK(PTURL(@"itms-services://?action=x", @"itms-services") && !PTStr(@"") && !PTStr(@3) && PTArray(@"x").count == 0, "the rest");
}

static void testCatalog(void) {
    PTCatalog *c = [PTCatalog catalogWithJSON:catalogJSON(@"nPhone", @"8")];
    CHECK(c.apps.count == 2 && c.devices.count == 2 && [c.device isEqualToString:@"nPhone"], "well-formed apps and devices only");
    PTApp *sofa = [c appWithBundle:@"tools.robs.sofa"];
    CHECK(sofa.size == 1834522 && sofa.forPhone && sofa.forPad && [sofa.minOS isEqualToString:@"15.0"] && sofa.icon && sofa.profileExpires
          && [sofa.previous.build isEqualToString:@"6"] && !sofa.previous.notes && sofa.previous.published, "details");
    CHECK([sofa stateOn:@"nPhone"] == PTInstallBehind && [sofa stateOn:@"nPad"] == PTInstallCurrent && [sofa stateOn:@"nMac"] == PTInstallUnknown
          && [sofa stateOn:nil] == PTInstallUnknown, "per device");
    CHECK(c.updatesForThisDevice.count == 1 && [c deviceWithID:@"nPad"].kind == PTDevicePad && [c deviceWithID:@"nPhone"].kind == PTDeviceOther,
          "updates for this device; kinds from the model");
    PTCatalog *old = [PTCatalog catalogWithJSON:@{@"apps": @[appJSON(@"tools.robs.sofa", @"8", @[])]}];
    CHECK(old && !old.device && old.devices.count == 0 && old.updatesForThisDevice.count == 0, "a portal from before the reports");
    CHECK(![PTCatalog catalogWithJSON:@{@"code": @"x"}] && ![PTCatalog catalogWithJSON:@[]], "not a catalog");
}

static void testProfile(void) {
    PTProfile *p = [PTProfile profileWithJSON:@{@"expires": @"2027-12-05T10:00:00Z", @"certExpires": @"2027-11-30T09:00:00Z", @"updated": [NSNull null],
        @"devices": @[@{@"name": @"iPad", @"udid": @"A", @"class": @"IPAD", @"tailnet": [NSNull null], @"apps": @[@"tools.robs.sofa"]},
                      @{@"name": @"x"}]}];
    PTProfileDevice *d = p.devices.firstObject;
    CHECK(p.devices.count == 1 && d.pad && !d.tailnet && d.apps.count == 1 && !p.updated, "devices");
    CHECK([p.runsOut isEqualToDate:p.certExpires], "the earlier end");
    CHECK(![PTProfile profileWithJSON:@{}], "not a profile");
}

static void testAnswers(void) {
    CHECK([PTAnswer answerWithStatus:200 body:json(@{@"apps": @[]}) error:nil].outcome == PTOutcomeOK, "ok");
    PTAnswer *r = [PTAnswer answerWithStatus:403 body:json(@{@"code": @"not_allowed", @"message": @"Nein."}) error:nil];
    CHECK(r.outcome == PTOutcomeRefused && [r.message isEqualToString:@"Nein."], "refused");
    CHECK([PTAnswer answerWithStatus:503 body:json(@{@"code": @"not_ready"}) error:nil].outcome == PTOutcomeNotReady, "not ready");
    CHECK([PTAnswer answerWithStatus:0 body:nil error:[NSError errorWithDomain:NSURLErrorDomain code:-1009 userInfo:nil]].outcome == PTOutcomeOffline, "offline");
    CHECK([PTAnswer answerWithStatus:404 body:json(@{@"code": @"not_found"}) error:nil].outcome == PTOutcomeUnexpected
          && [PTAnswer answerWithStatus:403 body:nil error:nil].outcome == PTOutcomeUnexpected, "no portal's answer");
}

static void testNews(void) {
    PTCatalog *c = [PTCatalog catalogWithJSON:catalogJSON(@"nPhone", @"8")];
    CHECK([PTNews newsIn:c known:nil].count == 0, "the first catalog is the baseline");
    NSDictionary *known = @{@"tools.robs.sofa": @"7"};
    NSArray *news = [PTNews newsIn:c known:known];
    PTNewsItem *a = news.firstObject, *b = news.lastObject;
    CHECK(news.count == 2 && !a.newApp && a.installed && [a.app.current.build isEqualToString:@"8"] && b.newApp && !b.installed, "a new build, a new app");
    CHECK([PTNews newsIn:c known:[PTNews knownOf:c]].count == 0, "known: nothing new");
    PTCatalog *onPad = [PTCatalog catalogWithJSON:catalogJSON(@"nPad", @"8")];
    NSDictionary *both = @{@"tools.robs.sofa": @"7", @"tools.robs.xournal": @"3"};
    CHECK([PTNews newsIn:onPad known:both].count == 0, "this device runs it already");
}

static void testCache(void) {
    NSURL *dir = [NSURL fileURLWithPath:[NSTemporaryDirectory() stringByAppendingPathComponent:[[NSUUID UUID] UUIDString]] isDirectory:YES];
    PTCache *c = [[PTCache alloc] initWithDirectory:dir];
    CHECK(!c.catalog && !c.catalogAt && !c.known && !c.profile, "empty");
    NSDate *at = [NSDate dateWithTimeIntervalSince1970:1796501400];
    [c keepCatalog:json(catalogJSON(@"nPhone", @"8")) at:at];
    c.known = @{@"a.b": @"1"};
    PTCache *again = [[PTCache alloc] initWithDirectory:dir];
    CHECK(again.catalog.apps.count == 2 && [again.catalogAt isEqualToDate:at] && [again.known[@"a.b"] isEqualToString:@"1"], "kept: %s", again.catalogAt.description.UTF8String);
    [NSFileManager.defaultManager removeItemAtURL:dir error:nil];
}

// a refresh: the self check first (it makes this device known), then the catalog and the profile
static void testRefresh(void) {
    NSURL *dir = [NSURL fileURLWithPath:[NSTemporaryDirectory() stringByAppendingPathComponent:[[NSUUID UUID] UUIDString]] isDirectory:YES];
    PTState *s = [[PTState alloc] initWithPortal:[NSURL URLWithString:@"https://apps.example.ts.net/"] bundle:@"tools.robs.devportal" build:@"5"
                                           cache:[[PTCache alloc] initWithDirectory:dir]];
    NSMutableArray *asked = [NSMutableArray array];
    __block NSInteger catalogStatus = 0;   // 0: offline first
    DPFetch fetch = ^(NSURLRequest *r, DPFetchDone done) {
        NSString *path = r.URL.path, *q = r.URL.query;
        [asked addObject:q ? [path stringByAppendingFormat:@"?%@", q] : path];
        dispatch_async(dispatch_get_main_queue(), ^{
            if ([path isEqualToString:@"/api/apps"]) done(catalogStatus, catalogStatus ? json(catalogJSON(@"nPhone", @"8")) : nil, nil);
            else if ([path isEqualToString:@"/api/profile"]) done(200, json(@{@"devices": @[]}), nil);
            else done(404, json(@{@"code": @"not_published"}), nil);
        });
    };
    s.portal.fetch = fetch;
    s.selfCheck.fetch = fetch;
    s.active = YES;
    CHECK(s.link == PTLinkUnknown && !s.catalog, "nothing yet");
    [s refresh];
    [[NSRunLoop mainRunLoop] runUntilDate:[NSDate dateWithTimeIntervalSinceNow:0.3]];
    CHECK(asked.count == 2 && [asked[0] isEqualToString:@"/api/apps/tools.robs.devportal?installed=5"] && [asked[1] isEqualToString:@"/api/apps"],
          "self check first: %s", [asked componentsJoinedByString:@" "].UTF8String);
    CHECK(s.link == PTLinkOffline && !s.loading, "offline");
    catalogStatus = 200;
    [[NSRunLoop mainRunLoop] runUntilDate:[NSDate dateWithTimeIntervalSinceNow:1.5]];   // the retry after 1 s
    CHECK(s.link == PTLinkLive && s.catalog.apps.count == 2 && s.profile && !s.loading, "live after the retry: %ld", (long)s.link);
    CHECK([s.cache.known[@"tools.robs.sofa"] isEqualToString:@"8"] && s.cache.catalog, "kept, and known");
    CHECK([PTState retryDelay:0] == 1 && [PTState retryDelay:3] == 8 && [PTState retryDelay:9] == 60, "backoff");
    s.active = NO;
    [NSFileManager.defaultManager removeItemAtURL:dir error:nil];
    PTState *off = [[PTState alloc] initWithPortal:nil bundle:@"x.y" build:@"1" cache:[[PTCache alloc] initWithDirectory:dir]];
    CHECK(off.link == PTLinkOff && !off.portal, "no portal: off");
    [NSFileManager.defaultManager removeItemAtURL:dir error:nil];
}

int main(void) {
    @autoreleasepool {
        testJSON();
        testCatalog();
        testProfile();
        testAnswers();
        testNews();
        testCache();
        testRefresh();
        DPTestsRun(&checks, &failures);
        printf("%d checks, %d failed\n", checks, failures);
    }
    return failures ? 1 : 0;
}
