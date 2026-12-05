#import "PTNotifications.h"
#import "PTNews.h"
#import "PTFormat.h"

NSString *const PTNotificationsChanged = @"PTNotificationsChanged";
NSString *const PTOpenAppRequested = @"PTOpenAppRequested";

static NSString *const kDeclined = @"PTNotificationsOfferDeclined";

@implementation PTNotifications {
    BOOL _known;   // status was asked at least once
}

+ (instancetype)shared {
    static PTNotifications *n;
    static dispatch_once_t once;
    dispatch_once(&once, ^{ n = [self new]; });
    return n;
}

- (void)start {
    UNUserNotificationCenter.currentNotificationCenter.delegate = self;
    [self refresh];
}

- (void)refresh {
    [UNUserNotificationCenter.currentNotificationCenter getNotificationSettingsWithCompletionHandler:^(UNNotificationSettings *s) {
        dispatch_async(dispatch_get_main_queue(), ^{
            BOOL changed = !self->_known || self->_status != s.authorizationStatus;
            self->_known = YES;
            self->_status = s.authorizationStatus;
            if (changed) [NSNotificationCenter.defaultCenter postNotificationName:PTNotificationsChanged object:self];
        });
    }];
}

- (BOOL)shouldOffer {
    return _known && _status == UNAuthorizationStatusNotDetermined && ![NSUserDefaults.standardUserDefaults boolForKey:kDeclined];
}

- (void)requestAuthorization {
    UNAuthorizationOptions o = UNAuthorizationOptionAlert | UNAuthorizationOptionBadge | UNAuthorizationOptionSound;
    [UNUserNotificationCenter.currentNotificationCenter requestAuthorizationWithOptions:o completionHandler:^(BOOL granted, NSError *error) {
        if (error) NSLog(@"portal: notifications: %@", error);
        dispatch_async(dispatch_get_main_queue(), ^{ [self refresh]; });
    }];
}

- (void)declineOffer {
    [NSUserDefaults.standardUserDefaults setBool:YES forKey:kDeclined];
    [NSNotificationCenter.defaultCenter postNotificationName:PTNotificationsChanged object:self];
}

- (void)post:(NSArray *)news {
    UNUserNotificationCenter *c = UNUserNotificationCenter.currentNotificationCenter;
    for (PTNewsItem *item in news) {
        DPRelease *r = item.app.current;
        UNMutableNotificationContent *content = [UNMutableNotificationContent new];
        if (item.newApp) content.title = [NSString stringWithFormat:@"Neu im Portal: %@", r.name];
        else if (item.installed) content.title = [NSString stringWithFormat:@"Update für %@", r.name];
        else content.title = [NSString stringWithFormat:@"Neue Version von %@", r.name];
        NSString *notes = [[r.notes componentsSeparatedByString:@"\n"] firstObject];
        content.body = notes.length ? [NSString stringWithFormat:@"Version %@ – %@", PTVersionText(r.version, r.build), notes]
                                    : [NSString stringWithFormat:@"Version %@ ist verfügbar.", PTVersionText(r.version, r.build)];
        content.sound = UNNotificationSound.defaultSound;
        content.threadIdentifier = @"builds";
        content.userInfo = @{@"bundle": r.bundle};
        // one per app: a newer build replaces the notice about the one before
        UNNotificationRequest *req = [UNNotificationRequest requestWithIdentifier:[@"build." stringByAppendingString:r.bundle]
                                                                          content:content trigger:nil];
        [c addNotificationRequest:req withCompletionHandler:^(NSError *error) {
            if (error) NSLog(@"portal: notification %@: %@", r.bundle, error);
        }];
    }
}

#pragma mark UNUserNotificationCenterDelegate

// in front the catalog shows the news itself
- (void)userNotificationCenter:(UNUserNotificationCenter *)center willPresentNotification:(UNNotification *)notification
         withCompletionHandler:(void (^)(UNNotificationPresentationOptions))completionHandler {
    completionHandler(UNNotificationPresentationOptionList);
}

- (void)userNotificationCenter:(UNUserNotificationCenter *)center didReceiveNotificationResponse:(UNNotificationResponse *)response
         withCompletionHandler:(void (^)(void))completionHandler {
    NSString *bundle = response.notification.request.content.userInfo[@"bundle"];
    if ([bundle isKindOfClass:[NSString class]])
        [NSNotificationCenter.defaultCenter postNotificationName:PTOpenAppRequested object:self userInfo:@{@"bundle": bundle}];
    completionHandler();
}

@end
