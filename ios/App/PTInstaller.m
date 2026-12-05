#import "PTInstaller.h"
#import <os/log.h>

NSString *const PTInstallerChanged = @"PTInstallerChanged";

// how long the Portal is in front before the queue opens the next install: the viewer sees which app
// comes next and can stop it
static const NSTimeInterval kNextAfter = 1.5;

@implementation PTInstaller {
    NSMutableArray *_queue;      // PTApp, not yet opened
    BOOL _waitingForReturn;      // an install was opened: the next one when the Portal comes back
    NSUInteger _generation;
}

+ (instancetype)shared {
    static PTInstaller *i;
    static dispatch_once_t once;
    dispatch_once(&once, ^{ i = [self new]; });
    return i;
}

- (void)open:(NSArray *)urls name:(NSString *)name {
    DPOpenInOrder(urls, ^(NSURL *url, void (^opened)(BOOL)) {
        [UIApplication.sharedApplication openURL:url options:@{} completionHandler:^(BOOL ok) {
            // public: which URL was opened is what tells whether Safari got it (NSLog's arguments show as <private>)
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wunknown-attributes"   // the SDK's os_log macro names an attribute clang-22 doesn't know
            os_log(OS_LOG_DEFAULT, "portal: install %{public}@: %{public}@ %{public}@", name, ok ? @"opened" : @"could not open", url.absoluteString);
#pragma clang diagnostic pop
            opened(ok);
        }];
    }, ^(NSURL *opened) {
        if (!opened) NSLog(@"portal: install %@: nothing could be opened", name);
    });
}

- (void)install:(PTApp *)app {
    [self installRelease:app.current];
}

- (void)installRelease:(DPRelease *)release {
    [self open:release.installURLs name:release.name];
}

- (void)installPrevious:(PTApp *)app {
    PTPrevious *p = app.previous;
    if (!p) return;
    NSMutableArray *urls = [NSMutableArray array];
    if (app.current.page) {   // the https page in Safari (see the header), then the plain page
        NSString *s = app.current.page.absoluteString;
        if ([s hasSuffix:@"/"]) s = [s substringToIndex:s.length - 1];
        NSURL *page = [NSURL URLWithString:[s stringByAppendingFormat:@"/builds/%@/install", p.build]];
        NSURL *safari = DPSafariURL(page);
        if (safari) [urls addObject:safari];
        if (page) [urls addObject:page];
    }
    [urls addObject:p.install];
    [self open:urls name:[app.current.name stringByAppendingFormat:@" %@", p.build]];
}

- (void)installAll:(NSArray *)apps {
    NSString *me = NSBundle.mainBundle.bundleIdentifier;
    NSMutableArray *q = [NSMutableArray array];
    PTApp *own = nil;
    for (PTApp *a in apps) {
        if ([a.current.bundle isEqualToString:me]) own = a;
        else [q addObject:a];
    }
    if (own) [q addObject:own];
    if (!q.count) return;
    _queue = q;
    _queueTotal = q.count;
    _queueStarted = 0;
    _queueRunning = YES;
    [self openNext];
}

- (void)openNext {
    _generation++;
    PTApp *a = _queue.firstObject;
    if (!a) { [self finish]; return; }
    [_queue removeObjectAtIndex:0];
    _queueStarted++;
    _queueCurrent = a.current.name;
    _waitingForReturn = YES;
    [self changed];
    [self install:a];
}

- (void)becameActive {
    if (!_queueRunning || !_waitingForReturn) return;
    _waitingForReturn = NO;
    if (!_queue.count) { [self finish]; return; }
    [self changed];   // the card shows what comes next
    NSUInteger generation = ++_generation;
    __weak PTInstaller *me = self;
    dispatch_after(dispatch_time(DISPATCH_TIME_NOW, (int64_t)(kNextAfter * NSEC_PER_SEC)), dispatch_get_main_queue(), ^{
        PTInstaller *s = me;
        if (!s || s->_generation != generation || !s->_queueRunning) return;
        if (UIApplication.sharedApplication.applicationState != UIApplicationStateActive) {   // left meanwhile: when back
            s->_waitingForReturn = YES;
            return;
        }
        [s openNext];
    });
}

- (NSString *)queueNext {
    PTApp *a = _queue.firstObject;
    return a.current.name;
}

- (void)cancelAll { [self finish]; }

- (void)finish {
    _generation++;
    _queue = nil;
    _queueRunning = NO;
    _waitingForReturn = NO;
    _queueCurrent = nil;
    [self changed];
}

- (void)changed {
    [NSNotificationCenter.defaultCenter postNotificationName:PTInstallerChanged object:self];
}

@end
