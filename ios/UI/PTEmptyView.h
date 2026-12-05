// PTEmptyView - what a list shows while it has nothing: a symbol, a title, a text, maybe a button
// (no portal in this build, the portal refuses this device, the first load, nothing published).
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTEmptyView : UIView
- (void)showSymbol:(NSString *)symbol title:(NSString *)title text:(nullable NSString *)text
            button:(nullable NSString *)button busy:(BOOL)busy;
@property (nonatomic, copy, nullable) void (^onButton)(void);
@end

NS_ASSUME_NONNULL_END
