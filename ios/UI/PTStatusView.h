// PTStatusView - one calm line about the connection above a list: "Aktualisiert gerade eben",
// "Offline – Stand vor 5 Min.", "Portal prüft den Zugang …", with a spinner while asking. Never a dialog:
// the list below stays usable with what was known.
#import <UIKit/UIKit.h>

NS_ASSUME_NONNULL_BEGIN

@interface PTStatusView : UIView
- (void)showSymbol:(nullable NSString *)symbol text:(NSString *)text tint:(UIColor *)tint busy:(BOOL)busy;
@end

NS_ASSUME_NONNULL_END
