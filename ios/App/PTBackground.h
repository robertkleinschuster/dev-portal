// PTBackground - the catalog checked in the background (BGAppRefreshTask "tools.robs.devportal.refresh",
// Info.plist BGTaskSchedulerPermittedIdentifiers + UIBackgroundModes fetch): when iOS grants a refresh,
// GET api/apps, the news against the known builds (PTNews) as notifications (PTNotifications), the
// catalog kept for the next launch, the badge = updates for this device. iOS decides when (it learns how
// often the app is used); the app asks for every 30 minutes at the earliest.
//
// A push later (APNs, content-available) would call `checkNow:` - the same check.
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTBackground : NSObject
+ (instancetype)shared;
// registers the task's handler; must be called before the app finishes launching
- (void)registerTask;
// asks iOS for the next refresh (when the app goes to the background)
- (void)schedule;
// one check; `done(YES)` when the portal answered (also used by a push later)
- (void)checkNow:(void (^)(BOOL answered))done;
// the badge: the number of updates for this device (0 clears it)
+ (void)setBadge:(NSInteger)count;
@end

NS_ASSUME_NONNULL_END
