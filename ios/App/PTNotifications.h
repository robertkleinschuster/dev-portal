// PTNotifications - local notifications about new builds (UNUserNotificationCenter).
//
// Asking: never at launch. The catalog offers it once it has shown something (a card: "Benachrichtigen?"),
// and iOS's own question comes only when the viewer taps "Aktivieren"; "Nicht jetzt" hides the card for
// good (Einstellungen in iOS can still turn them on). Posting: PTBackground's refresh with the news of
// PTNews - one notification per app, replaced by a newer build of the same app. A tap opens the app's page.
//
// Push later: an APNs push would only wake the same refresh (content-available) - nothing here changes.
#import <UIKit/UIKit.h>
#import <UserNotifications/UserNotifications.h>

NS_ASSUME_NONNULL_BEGIN

extern NSString *const PTNotificationsChanged;
// posted with userInfo {"bundle": ...} when a notification about an app is tapped
extern NSString *const PTOpenAppRequested;

@interface PTNotifications : NSObject <UNUserNotificationCenterDelegate>
+ (instancetype)shared;
// becomes the notification center's delegate (call at launch)
- (void)start;
@property (nonatomic, readonly) UNAuthorizationStatus status;   // as last asked (refresh)
- (void)refresh;
// the catalog offers notifications: not decided yet and not declined in the card
@property (nonatomic, readonly) BOOL shouldOffer;
- (void)requestAuthorization;
- (void)declineOffer;
// one notification per news item (PTNewsItem); nothing unless authorized
- (void)post:(NSArray *)news;
@end

NS_ASSUME_NONNULL_END
