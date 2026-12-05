// PTAppIconView - an app's icon as the home screen shows it (continuous rounded corners, a hairline edge);
// until it is loaded (or when the app has none) the app's initial on the accent.
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTAppIconView : UIView
- (instancetype)initWithSize:(CGFloat)size;
// the app's name (for the initial) and its icon's URL (nil: none)
- (void)showName:(NSString *)name icon:(nullable NSURL *)icon;
// a picture of its own (the Portal's own icon from the bundle)
- (void)showImage:(UIImage *)image;
@end

NS_ASSUME_NONNULL_END
