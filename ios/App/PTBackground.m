#import "PTBackground.h"
#import <BackgroundTasks/BackgroundTasks.h>
#import "PTState.h"
#import "PTNews.h"
#import "PTNotifications.h"

static NSString *const kTask = @"tools.robs.devportal.refresh";
static const NSTimeInterval kEvery = 30 * 60;

@implementation PTBackground

+ (instancetype)shared {
    static PTBackground *b;
    static dispatch_once_t once;
    dispatch_once(&once, ^{ b = [self new]; });
    return b;
}

- (void)registerTask {
    __weak PTBackground *me = self;
    BOOL ok = [BGTaskScheduler.sharedScheduler registerForTaskWithIdentifier:kTask usingQueue:dispatch_get_main_queue()
                                                               launchHandler:^(BGTask *task) { [me run:(BGAppRefreshTask *)task]; }];
    if (!ok) NSLog(@"portal: background: could not register %@", kTask);
}

- (void)schedule {
    if (!PTState.shared.portal) return;
    BGAppRefreshTaskRequest *r = [[BGAppRefreshTaskRequest alloc] initWithIdentifier:kTask];
    r.earliestBeginDate = [NSDate dateWithTimeIntervalSinceNow:kEvery];
    NSError *error;
    if (![BGTaskScheduler.sharedScheduler submitTaskRequest:r error:&error]) NSLog(@"portal: background: %@", error);
}

- (void)run:(BGAppRefreshTask *)task {
    [self schedule];   // the next one, whatever this one finds
    __block BOOL over = NO;
    __weak BGAppRefreshTask *weakTask = task;   // the task keeps its handler
    task.expirationHandler = ^{ over = YES; [weakTask setTaskCompletedWithSuccess:NO]; };
    [self checkNow:^(BOOL answered) {
        if (!over) [task setTaskCompletedWithSuccess:answered];
    }];
}

- (void)checkNow:(void (^)(BOOL))done {
    PTPortal *portal = PTState.shared.portal;
    if (!portal) { done(NO); return; }
    PTCache *cache = PTState.shared.cache;
    [portal loadCatalog:^(PTAnswer *a, PTCatalog *c) {
        if (!c) { NSLog(@"portal: background: no catalog (%ld)", (long)a.outcome); done(NO); return; }
        NSArray *news = [PTNews newsIn:c known:cache.known];
        NSLog(@"portal: background: %lu apps, %lu new builds", (unsigned long)c.apps.count, (unsigned long)news.count);
        [cache keepCatalog:a.body at:[NSDate date]];
        cache.known = [PTNews knownOf:c];
        [PTNotifications.shared post:news];
        [PTBackground setBadge:(NSInteger)c.updatesForThisDevice.count];
        done(YES);
    }];
}

+ (void)setBadge:(NSInteger)count {
    if (PTNotifications.shared.status != UNAuthorizationStatusAuthorized) return;
    UNUserNotificationCenter *c = UNUserNotificationCenter.currentNotificationCenter;
    if ([c respondsToSelector:@selector(setBadgeCount:withCompletionHandler:)]) {   // iOS 16
#pragma clang diagnostic push
#pragma clang diagnostic ignored "-Wunguarded-availability-new"
        [c setBadgeCount:count withCompletionHandler:nil];
#pragma clang diagnostic pop
    } else {
        UIApplication.sharedApplication.applicationIconBadgeNumber = count;
    }
}

@end
