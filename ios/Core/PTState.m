#import "PTState.h"
#import "PTNews.h"

NSString *const PTStateChanged = @"PTStateChanged";

static const NSTimeInterval kRetryFirst = 1, kRetryMax = 60;

@implementation PTState {
    BOOL _afterSelfCheck;     // the catalog is asked once the self check answered
    NSUInteger _retries;
    NSUInteger _generation;   // a scheduled retry runs only while it is the latest
}

+ (instancetype)shared {
    static PTState *s;
    static dispatch_once_t once;
    dispatch_once(&once, ^{
        NSDictionary *info = NSBundle.mainBundle.infoDictionary;
        NSString *portal = [info[@"DevPortalURL"] isKindOfClass:[NSString class]] ? info[@"DevPortalURL"] : nil;
        s = [[self alloc] initWithPortal:portal ? [NSURL URLWithString:portal] : nil
                                  bundle:NSBundle.mainBundle.bundleIdentifier ?: @""
                                   build:[info[@"CFBundleVersion"] isKindOfClass:[NSString class]] ? info[@"CFBundleVersion"] : @""
                                   cache:[PTCache shared]];
    });
    return s;
}

- (instancetype)initWithPortal:(NSURL *)portal bundle:(NSString *)bundle build:(NSString *)build cache:(PTCache *)cache {
    if ((self = [super init])) {
        _portal = [[PTPortal alloc] initWithBase:portal];
        _selfCheck = [[DPUpdateCheck alloc] initWithPortal:_portal ? portal : nil bundle:bundle installedBuild:build];
        _cache = cache;
        _link = _portal ? PTLinkUnknown : PTLinkOff;
        _catalog = [cache catalog];
        _catalogAt = _catalog ? cache.catalogAt : nil;
        _profile = [cache profile];
        __weak PTState *me = self;
        _selfCheck.changed = ^{ [me selfCheckChanged]; };
    }
    return self;
}

+ (NSTimeInterval)retryDelay:(NSUInteger)n {
    return n >= 6 ? kRetryMax : MIN(kRetryMax, kRetryFirst * (double)(1u << n));
}

- (void)setActive:(BOOL)active {
    _active = active;
    _selfCheck.active = active;
    if (!active) _generation++;   // a waiting retry is dropped
}

- (void)refresh {
    if (!_portal || _loading) return;
    _generation++;
    _loading = YES;
    [self changed];
    if (_selfCheck.state == DPUpdateOff) { [self loadCatalog]; return; }
    _afterSelfCheck = YES;
    if (!_selfCheck.asking) [_selfCheck check];
}

- (void)selfCheckChanged {
    if (_afterSelfCheck && !_selfCheck.asking) {
        _afterSelfCheck = NO;
        [self loadCatalog];   // whatever the self check heard: the catalog decides the link
        return;
    }
    [self changed];
}

- (void)loadCatalog {
    __weak PTState *me = self;
    [_portal loadCatalog:^(PTAnswer *a, PTCatalog *c) {
        PTState *s = me;
        if (!s) return;
        if (a.outcome == PTOutcomeOK) {
            [s gotCatalog:c body:a.body];
            [s->_portal loadProfile:^(PTAnswer *pa, PTProfile *p) { [me gotProfile:p body:pa.body]; }];
        } else {
            [s finish:a];
        }
    }];
}

- (void)gotCatalog:(PTCatalog *)c body:(NSData *)body {
    NSDate *now = [NSDate date];
    _catalog = c;
    _catalogAt = now;
    _link = PTLinkLive;
    _refusal = nil;
    [_cache keepCatalog:body at:now];
    _cache.known = [PTNews knownOf:c];   // seen in front: nothing of it is news for a notification
    [self changed];
}

- (void)gotProfile:(PTProfile *)p body:(NSData *)body {
    if (p) {   // a portal without the route keeps the profile unknown; the catalog is what counts
        _profile = p;
        [_cache keepProfile:body at:[NSDate date]];
    }
    _loading = NO;
    _retries = 0;
    [self changed];
}

- (void)finish:(PTAnswer *)a {
    _loading = NO;
    switch (a.outcome) {
        case PTOutcomeRefused: _link = PTLinkRefused; _refusal = a.message; break;
        case PTOutcomeNotReady: _link = PTLinkNotReady; break;
        case PTOutcomeOffline: _link = PTLinkOffline; break;
        default: _link = PTLinkUnexpected; break;
    }
    if (a.outcome == PTOutcomeRefused) _retries = 0;
    else [self retry];
    [self changed];
}

- (void)retry {
    if (!_active) return;
    NSUInteger generation = ++_generation;
    NSTimeInterval wait = [PTState retryDelay:_retries++];
    __weak PTState *me = self;
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(wait * NSEC_PER_SEC)), dispatch_get_main_queue(), ^{
        PTState *s = me;
        if (s && s->_generation == generation && s->_active) [s refresh];
    });
}

- (void)changed {
    [NSNotificationCenter.defaultCenter postNotificationName:PTStateChanged object:self];
}

@end
