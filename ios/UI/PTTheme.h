// PTTheme - the Portal app's look: system colours (light and dark follow the device), one accent, and the
// type scale (Dynamic Type). Every screen takes its colours and fonts from here.
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTTheme : NSObject
@property (class, nonatomic, readonly) UIColor *accent;      // the portal's indigo
@property (class, nonatomic, readonly) UIColor *good;        // current
@property (class, nonatomic, readonly) UIColor *behind;      // an update waits
@property (class, nonatomic, readonly) UIColor *alarm;       // runs out soon, refused
// a Dynamic Type font of `style` in `weight` (follows the viewer's text size)
+ (UIFont *)font:(UIFontTextStyle)style weight:(UIFontWeight)weight;
// an SF Symbol in a text style's size
+ (nullable UIImage *)symbol:(NSString *)name style:(UIFontTextStyle)style;
// a label of a text style, wrapping, adjusting to the text size
+ (UILabel *)label:(UIFontTextStyle)style weight:(UIFontWeight)weight color:(UIColor *)color;
@end

NS_ASSUME_NONNULL_END
