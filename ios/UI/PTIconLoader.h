// PTIconLoader - the apps' icons from the portal. An icon's URL names its build (docs/api.md "Files"), so
// it never changes under its URL: kept in memory and in Caches/icons for good, loaded once, one request
// per URL however many views ask. Main thread.
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTIconLoader : NSObject
+ (instancetype)shared;
// the icon if it is at hand (memory or disk), else nil and `done` is called once it is loaded (not on failure)
- (nullable UIImage *)iconFor:(NSURL *)url done:(void (^)(UIImage *icon))done;
@end

NS_ASSUME_NONNULL_END
